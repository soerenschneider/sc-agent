package http_replication

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"hash/fnv"
	"io"
	"math/rand/v2"
	"net/http"
	"sync"
	"time"

	"github.com/rs/zerolog/log"
	"github.com/soerenschneider/sc-agent/internal/domain/http_replication"
	"github.com/soerenschneider/sc-agent/internal/metrics"
	"github.com/soerenschneider/sc-agent/pkg"
)

const (
	logComponent             = "component"
	httpReplicationComponent = "http-replication"
	defaultInterval          = 10 * time.Minute

	// maxSignatureSize limits the size of downloaded detached signatures
	maxSignatureSize = 1024 * 1024
)

type Client interface {
	Do(req *http.Request) (*http.Response, error)
}

type StorageImplementation interface {
	Read() ([]byte, error)
	CanRead() error
	Write([]byte) error
}

type Service struct {
	client       Client
	managedItems map[string]http_replication.ReplicationItem
	cache        map[string]string
	once         sync.Once
	interval     time.Duration
}

func New(client Client, items []http_replication.ReplicationItem) (*Service, error) {
	if client == nil {
		return nil, errors.New("empty client passed")
	}

	managedItems := map[string]http_replication.ReplicationItem{}
	for _, item := range items {
		managedItems[item.ReplicationConf.Id] = item
	}

	ret := &Service{
		client:       client,
		managedItems: managedItems,
		cache:        map[string]string{},
		interval:     defaultInterval,
	}

	return ret, nil
}

func (s *Service) GetReplicationItem(id string) (http_replication.ReplicationItem, error) {
	item, found := s.managedItems[id]
	if !found {
		return http_replication.ReplicationItem{}, http_replication.ErrHttpReplicationItemNotFound
	}

	item.Status = http_replication.Unknown
	_, found = s.cache[id]
	if found {
		item.Status = http_replication.Synced
	}

	return item, nil
}

func (s *Service) GetReplicationItems() ([]http_replication.ReplicationItem, error) {
	ret := make([]http_replication.ReplicationItem, len(s.managedItems))

	idx := 0
	for key := range s.managedItems {
		ret[idx], _ = s.GetReplicationItem(key)
		idx++
	}

	return ret, nil
}

func (s *Service) StartReplication(ctx context.Context) {
	s.once.Do(func() {
		if len(s.managedItems) == 0 {
			log.Warn().Str(logComponent, httpReplicationComponent).Msg("no certificates defined, not scheduling auto-renewals")
			return
		}

		log.Info().Str(logComponent, httpReplicationComponent).Msgf("start replication of %d items", len(s.managedItems))
		jitter := 5 * time.Minute
		checkInterval := s.interval - (jitter / 2)
		ticker := time.NewTicker(checkInterval)
		s.autoRenew(ctx)

		for {
			select {
			case <-ctx.Done():
				ticker.Stop()
				return
			case <-ticker.C:
				time.Sleep(rand.N(jitter)) // #nosec G404
				s.autoRenew(ctx)
			}
		}
	})
}

func (s *Service) autoRenew(ctx context.Context) {
	for _, req := range s.managedItems {
		select {
		case <-ctx.Done():
			return
		default:
			if err := s.Replicate(ctx, req); err != nil {
				log.Error().Err(err).Str(logComponent, httpReplicationComponent).Str("id", req.ReplicationConf.Id).Msg("replicating item failed")
			}
		}
	}
}

func (s *Service) Replicate(ctx context.Context, conf http_replication.ReplicationItem) error {
	metrics.HttpReplicationTimestamp.WithLabelValues(conf.ReplicationConf.Id).SetToCurrentTime()
	metrics.HttpReplicationRequests.WithLabelValues(conf.ReplicationConf.Id).Inc()
	data, err := s.fetch(ctx, conf.ReplicationConf.Id, conf.ReplicationConf.Source, -1)
	if err != nil {
		return err
	}

	// verify the payload exactly as it is served, before it is decrypted or trimmed
	if conf.Signature != nil {
		signature, err := s.fetch(ctx, conf.ReplicationConf.Id, conf.Signature.Source, maxSignatureSize)
		if err != nil {
			return fmt.Errorf("could not fetch signature: %w", err)
		}
		if err := conf.Signature.Verifier.Verify(data, signature); err != nil {
			metrics.HttpReplicationErrors.WithLabelValues(conf.ReplicationConf.Id, "signature_errors").Inc()
			return err
		}
	}

	// decrypt before validating and hashing: age ciphertexts of the same plaintext differ, so the plaintext is what
	// gets compared to the file on disk
	if conf.Decrypter != nil {
		data, err = conf.Decrypter.Decrypt(data)
		if err != nil {
			metrics.HttpReplicationErrors.WithLabelValues(conf.ReplicationConf.Id, "decryption_errors").Inc()
			return fmt.Errorf("could not decrypt payload: %w", err)
		}
	}

	if conf.ReplicationConf.TrimWhitespaces {
		data = bytes.TrimSpace(data)
	}

	if len(bytes.TrimSpace(data)) == 0 {
		metrics.HttpReplicationErrors.WithLabelValues(conf.ReplicationConf.Id, "data_errors").Inc()
		return errors.New("empty payload")
	}

	return s.updateFile(data, conf)
}

// fetch downloads the given url. If limit is not negative, bodies exceeding limit bytes are rejected.
func (s *Service) fetch(ctx context.Context, id, url string, limit int64) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := s.client.Do(req)
	if err != nil {
		metrics.HttpReplicationErrors.WithLabelValues(id, "request_errors").Inc()
		return nil, err
	}

	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode/100 != 2 {
		metrics.HttpReplicationErrors.WithLabelValues(id, "request_errors").Inc()
		return nil, fmt.Errorf("wrong status code, expected 2xx got %d", resp.StatusCode)
	}

	var body io.Reader = resp.Body
	if limit >= 0 {
		body = io.LimitReader(resp.Body, limit+1)
	}
	data, err := io.ReadAll(body)
	if err != nil {
		metrics.HttpReplicationErrors.WithLabelValues(id, "data_errors").Inc()
		return nil, err
	}
	if limit >= 0 && int64(len(data)) > limit {
		metrics.HttpReplicationErrors.WithLabelValues(id, "data_errors").Inc()
		return nil, fmt.Errorf("response of %s exceeds %d bytes", url, limit)
	}
	return data, nil
}

func (s *Service) updateFile(data []byte, conf http_replication.ReplicationItem) error {
	hash := hashContent(data)

	oldHash, itemAlreadyCached := s.cache[conf.ReplicationConf.Id]
	if itemAlreadyCached && oldHash == hash {
		// item is already downloaded. let's check if the item on disk has been changed by a 3rd party since our last check.
		diskContent, err := conf.Destination.Read()
		if err == nil {
			diskHash := hashContent(diskContent)
			if diskHash == hash {
				// file exists locally and is identical to the item we downloaded, we're done
				return nil
			}
			log.Info().Str(logComponent, httpReplicationComponent).Str("id", conf.ReplicationConf.Id).Msg("noticed file has changed on disk, proceeding to overwrite")
		}
	}

	var validationSuccess = true
	if conf.ReplicationConf.FileValidation != nil {
		var err error
		validationSuccess, err = conf.ReplicationConf.FileValidation.Accept(data)
		if err != nil {
			return fmt.Errorf("could not validate replicated file: %w", err)
		}
	}

	if !validationSuccess {
		conf.Status = http_replication.ValidationFailed
		metrics.HttpReplicationErrors.WithLabelValues(conf.ReplicationConf.Id, "file_validation_failed").Inc()
		return http_replication.ErrFileValidationFailed
	}

	s.cache[conf.ReplicationConf.Id] = hash
	updateMetricsHash(conf.ReplicationConf.Id, data)

	if !itemAlreadyCached {
		read, err := conf.Destination.Read()
		if err == nil && hash == hashContent(read) {
			log.Debug().Str(logComponent, httpReplicationComponent).Str("id", conf.ReplicationConf.Id).Msg("file already exists locally")
			return nil
		}
	}

	log.Info().Str(logComponent, httpReplicationComponent).Str("id", conf.ReplicationConf.Id).Msg("writing item to disk")
	if err := conf.Destination.Write(data); err != nil {
		metrics.HttpReplicationErrors.WithLabelValues(conf.ReplicationConf.Id, "write_file").Inc()
		return err
	}

	if err := pkg.RunPostIssueHooks(conf.PostHooks); err != nil {
		metrics.HttpReplicationErrors.WithLabelValues(conf.ReplicationConf.Id, "post_hooks").Inc()
		return err
	}

	return nil
}

func hashContent(data []byte) string {
	hasher := sha256.New()
	hasher.Write(bytes.TrimSpace(data))
	hashBytes := hasher.Sum(nil)
	hashString := hex.EncodeToString(hashBytes)
	return hashString
}

func updateMetricsHash(id string, data []byte) {
	h := fnv.New64a()
	_, _ = h.Write(data)
	metrics.HttpReplicationFileHash.WithLabelValues(id).Set(float64(h.Sum64()))
}
