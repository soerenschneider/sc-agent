package config

import (
	"bytes"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"maps"
	"os"
	"os/user"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/caarlos0/env/v11"
	"github.com/rs/zerolog/log"
	"github.com/soerenschneider/sc-agent/internal/config/vault"
	"github.com/soerenschneider/sc-agent/internal/sysinfo"
	"gopkg.in/yaml.v3"
)

const (
	FileValidationTestSha256     = "sha256"
	FileValidationTestRegex      = "regex"
	FileValidationTestStartsWith = "starts_with"
	FileValidationTestEndsWith   = "ends_with"

	DefaultMqttClientIdPrefix = "sc-agent"
)

type Config struct {
	Http *Http `yaml:"http"`
	Mqtt *Mqtt `yaml:"mqtt"`
	Nats *Nats `yaml:"nats"`

	Packages           *Packages                 `yaml:"packages"`
	Acme               *vault.Acme               `yaml:"acme"`
	K0s                *K0s                      `yaml:"k0s"`
	PowerStatus        *PowerStatus              `yaml:"power_status"`
	Services           *Services                 `yaml:"services"`
	ReleaseWatcher     *ReleaseWatcher           `yaml:"release_watcher"`
	Libvirt            *Libvirt                  `yaml:"libvirt"`
	Wol                *Wol                      `yaml:"wol"`
	Nftables           *Nftables                 `yaml:"nftables"`
	SecretsReplication *vault.SecretsReplication `yaml:"secrets_replication"`
	SshSigner          *vault.SshPki             `yaml:"ssh_pki"`
	X509Pki            *vault.X509Pki            `yaml:"x509_pki"`
	RebootManager      *RebootManagerConfig      `yaml:"reboot_manager"`
	HttpReplication    *HttpReplication          `yaml:"http_replication"`

	Vault map[string]vault.Vault `yaml:"vault" validate:"dive"`

	// Age configures the machine's default age identity, which is used by all components that decrypt age encrypted
	// data.
	Age *Age `yaml:"age"`

	Metrics *Http `yaml:"metrics"`

	ConfigDir string `yaml:"config_dir"`
}

type Mqtt struct {
	Broker         string `yaml:"broker" validate:"omitempty,broker"`
	ClientId       string `yaml:"client_id" validate:"required_with=Broker ''"`
	CaCertFile     string `yaml:"tls_ca_cert" validate:"omitempty,file"`
	ClientCertFile string `yaml:"tls_client_cert" validate:"omitempty,required_unless=ClientKeyFile '',file"`
	ClientKeyFile  string `yaml:"tls_client_key" validate:"omitempty,required_unless=ClientCertFile '',file"`
	TlsInsecure    bool   `yaml:"tls_insecure"`

	TopicHostPrefix    string   `yaml:"topic_host_prefix" validate:"required_with=Broker '',required,printascii"`
	TopicGroupPrefixes []string `yaml:"topic_group_prefixes" validate:"omitempty,dive,required,printascii"`

	Enabled bool `yaml:"enabled"`
}

func (conf *Mqtt) UnmarshalYAML(node *yaml.Node) error {
	type Alias Mqtt // Create an alias to avoid recursion during unmarshalling

	// Define conf temporary struct with default values
	tmp := &Alias{
		Enabled: true,
	}

	hostname, err := os.Hostname()
	if err == nil {
		tmp.ClientId = fmt.Sprintf("%s-%s", DefaultMqttClientIdPrefix, hostname)
	}

	// Unmarshal the yaml data into the temporary struct
	if err := node.Decode(&tmp); err != nil {
		return err
	}

	// Assign the values from the temporary struct to the original struct
	*conf = Mqtt(*tmp)
	return nil
}

func (conf *Mqtt) UsesTlsClientCerts() bool {
	return len(conf.CaCertFile) > 0 && len(conf.ClientCertFile) > 0 && len(conf.ClientKeyFile) > 0
}

func (conf *Mqtt) TlsConfig() *tls.Config {
	log.Info().Str("component", "config").Msg("Building TLS config...")

	certPool, err := x509.SystemCertPool()
	if err != nil {
		log.Warn().Err(err).Str("component", "config").Msg("Could not get system cert pool")
		certPool = x509.NewCertPool()
	}

	if conf.UsesTlsClientCerts() {
		pemCerts, err := os.ReadFile(conf.CaCertFile)
		if err != nil {
			log.Error().Err(err).Str("component", "config").Msg("Could not read CA cert file")
		} else {
			certPool.AppendCertsFromPEM(pemCerts)
		}
	}

	tlsConf := &tls.Config{
		RootCAs:            certPool,
		ClientAuth:         tls.RequestClientCert,
		InsecureSkipVerify: conf.TlsInsecure, // #nosec G402
	}

	clientCertDefined := len(conf.ClientCertFile) > 0
	clientKeyDefined := len(conf.ClientKeyFile) > 0
	if clientCertDefined && clientKeyDefined {
		tlsConf.GetClientCertificate = func(info *tls.CertificateRequestInfo) (*tls.Certificate, error) {
			cert, err := tls.LoadX509KeyPair(conf.ClientCertFile, conf.ClientKeyFile)
			return &cert, err
		}
	}

	return tlsConf
}

type Http struct {
	Enabled        bool     `yaml:"enabled"`
	TlsCertFile    string   `yaml:"tls_cert_file" validate:"required_unless=TlsClientAuth false,omitempty,filepath"`
	TlsKeyFile     string   `yaml:"tls_key_file" validate:"required_unless=TlsClientAuth false,omitempty,filepath"`
	TlsCaFile      string   `yaml:"tls_ca_file" validate:"required_unless=TlsClientAuth false,omitempty,filepath"`
	TlsClientAuth  bool     `yaml:"tls_client_auth"`
	AllowedUserCns []string `yaml:"allowed_user_cns"`
	AllowedEmails  []string `yaml:"allowed_emails"`

	Address string `yaml:"address" validate:"hostname_port"`
}

func (conf *Http) UnmarshalYAML(node *yaml.Node) error {
	type Alias Http // Create an alias to avoid recursion during unmarshalling

	// Define conf temporary struct with default values
	tmp := &Alias{
		Enabled: true,
	}

	// Unmarshal the yaml data into the temporary struct
	if err := node.Decode(&tmp); err != nil {
		return err
	}

	// Assign the values from the temporary struct to the original struct
	*conf = Http(*tmp)
	return nil
}

type Nats struct {
	Url     string `yaml:"url" validate:"url"`
	Subject string `yaml:"subject" validate:"required"`
	Enabled bool   `yaml:"enabled"`
}

func (conf *Nats) UnmarshalYAML(node *yaml.Node) error {
	type Alias Nats // Create an alias to avoid recursion during unmarshalling

	// Define conf temporary struct with default values
	tmp := &Alias{
		Enabled: true,
	}

	// Unmarshal the yaml data into the temporary struct
	if err := node.Decode(&tmp); err != nil {
		return err
	}

	// Assign the values from the temporary struct to the original struct
	*conf = Nats(*tmp)
	return nil
}

type Packages struct {
	Enabled bool `yaml:"enabled"`
	UseSudo bool `yaml:"use_sudo"`
}

type ReleaseWatcher struct {
	Enabled bool `yaml:"enabled"`
}

type K0s struct {
	Enabled bool `yaml:"enabled"`
	UseSudo bool `yaml:"use_sudo"`
}

type PowerStatus struct {
	Enabled bool `yaml:"enabled"`
	UseSudo bool `yaml:"use_sudo"`
}

type Libvirt struct {
	Enabled bool `yaml:"enabled"`
	UseSudo bool `yaml:"use_sudo"`
}

type Wol struct {
	Enabled       bool              `yaml:"enabled"`
	Aliases       map[string]string `yaml:"aliases" validate:"required_if=Enabled true"`
	BroadcastAddr string            `yaml:"broadcast" validate:"required,ip"`
}

type Nftables struct {
	Enabled bool `yaml:"enabled"`
	UseSudo bool `yaml:"use_sudo"`
	// Sets maps an alias, used to address the set via the API, to a predefined named set
	Sets map[string]NftablesSet `yaml:"sets" validate:"required_if=Enabled true,dive"`
}

type NftablesSet struct {
	Family string `yaml:"family" validate:"required,oneof=ip ip6 inet arp bridge netdev"`
	Table  string `yaml:"table" validate:"required,printascii,excludesall= ;{}"`
	Set    string `yaml:"set" validate:"required,printascii,excludesall= ;{}"`
	// MaxTimeout optionally limits the timeout that can be requested when adding an element
	MaxTimeout string `yaml:"max_timeout" validate:"omitempty,duration"`
}

// Age configures the age identity of this machine.
type Age struct {
	IdentityFile string `yaml:"identity_file" validate:"required,file"`
}

// AgeIdentityFile returns the machine's age identity file, which is shared by all components. It returns an empty
// string if no age identity is configured.
func (conf Config) AgeIdentityFile() string {
	if conf.Age == nil {
		return ""
	}
	return conf.Age.IdentityFile
}

type HttpReplication struct {
	Enabled          bool                           `yaml:"enabled"`
	ReplicationItems map[string]HttpReplicationItem `yaml:"items" validate:"dive,required_if=Enabled true"`
}

type HttpReplicationItem struct {
	Source       string            `yaml:"source" validate:"http_url"`
	Destinations []string          `yaml:"dest" validate:"required"`
	PostHooks    map[string]string `yaml:"post_hooks"`
	Validation   *FileValidation   `yaml:"validation"`
	// AgeDecrypt decrypts the downloaded payload using the age identity configured in the global age section.
	AgeDecrypt bool `yaml:"age_decrypt"`
	// Signature verifies a detached signature of the downloaded payload before it is processed any further.
	Signature *SignatureVerification `yaml:"signature"`
}

// SignatureVerification configures the verification of a detached signature of a downloaded payload. The signature is
// made over the payload as it is served, i.e. over the ciphertext of encrypted payloads.
type SignatureVerification struct {
	Type string `yaml:"type" validate:"required,oneof=gpg"`
	// Source is the url of the detached signature.
	Source string `yaml:"source" validate:"required,http_url"`
	// PublicKeyFile contains the trusted public key(s), e.g. the output of "gpg --export --armor <key-id>".
	PublicKeyFile string `yaml:"public_key_file" validate:"required,file"`
}

type FileValidation struct {
	Test         string `yaml:"test" validate:"omitempty,oneof=sha256 regex starts_with ends_with"`
	Arg          string `yaml:"arg" validate:"required_with=Test"`
	InvertResult bool   `yaml:"invert_result"`
}

func (conf *HttpReplication) UnmarshalYAML(node *yaml.Node) error {
	type Alias HttpReplication // Create an alias to avoid recursion during unmarshalling

	// Define conf temporary struct with default values
	tmp := &Alias{
		Enabled: true,
	}

	// Unmarshal the yaml data into the temporary struct
	if err := node.Decode(&tmp); err != nil {
		return err
	}

	// Assign the values from the temporary struct to the original struct
	*conf = HttpReplication(*tmp)
	return nil
}

type Services struct {
	Enabled bool `yaml:"enabled"`
	UseSudo bool `yaml:"use_sudo"`

	UnitsAllowlist []string `yaml:"units_allowlist"`
	UnitsDenylist  []string `yaml:"units_denylist"`
}

func getDefaultConfig() Config {
	conf := Config{
		ReleaseWatcher: &ReleaseWatcher{
			Enabled: true,
		},
		Services: &Services{
			Enabled: runtime.GOOS == "linux",
		},
		Packages: &Packages{
			Enabled: sysinfo.Sysinfo.IsDebian() || sysinfo.Sysinfo.IsRedHat(),
		},
		PowerStatus: &PowerStatus{
			Enabled: false,
		},
	}

	return conf
}

func ReadConfig(confFile string) (*Config, error) {
	conf := getDefaultConfig()

	err := env.Parse(&conf)
	if err != nil {
		return nil, err
	}

	if err := readConfigFile(confFile, &conf); err != nil {
		return nil, err
	}

	if conf.ConfigDir != "" {
		if err := readConfigDir(conf.ConfigDir, &conf); err != nil {
			return nil, err
		}
	}

	return &conf, nil
}

func readConfigFile(confFile string, conf *Config) error {
	expandedConfFile, err := ExpandPath(confFile)
	if err != nil {
		log.Warn().Err(err).Msg("could not expand path, trying verbatim path")
		expandedConfFile = confFile
	}

	content, err := os.ReadFile(expandedConfFile)
	if err != nil {
		return err
	}

	decoder := yaml.NewDecoder(bytes.NewReader(content))
	decoder.KnownFields(true)
	return decoder.Decode(&conf)
}

func readConfigDir(confDir string, conf *Config) error {
	expandedConfDir, err := ExpandPath(confDir)
	if err != nil {
		log.Warn().Err(err).Str("path", confDir).Msg("could not expand path, trying verbatim path")
		expandedConfDir = confDir
	}
	configs, err := readConfigFiles(expandedConfDir)
	if err != nil && os.IsNotExist(err) {
		log.Warn().Err(err).Msg("could not read from conf.d dir")
		return nil
	}

	mergedConfigMap := make(map[string]interface{})
	for _, config := range configs {
		mergeMaps(mergedConfigMap, config)
	}

	if err := convertMapToStruct(mergedConfigMap, &conf); err != nil {
		return err
	}

	return nil
}

func readConfigFiles(dir string) ([]map[string]interface{}, error) {
	var configs []map[string]interface{}

	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		if filepath.Ext(path) == ".yaml" || filepath.Ext(path) == ".yml" {
			log.Info().Msgf("reading config file from %q", path)
			// the config dir is controlled by the operator, symlinks to config files elsewhere are allowed
			data, err := os.ReadFile(path) //nolint:gosec // G122: see above
			if err != nil {
				return err
			}
			var config map[string]interface{}
			if err := yaml.Unmarshal(data, &config); err != nil {
				return err
			}
			configs = append(configs, config)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return configs, nil
}

func mergeMaps(dst, src map[string]interface{}) {
	maps.Copy(dst, src)
}

// convertMapToStruct converts a map to a struct
func convertMapToStruct(m map[string]interface{}, s interface{}) error {
	yamlData, err := yaml.Marshal(m)
	if err != nil {
		return err
	}
	return yaml.Unmarshal(yamlData, s)
}

// ExpandPath expands the `~` in a path to the user's home directory.
func ExpandPath(path string) (string, error) {
	if strings.HasPrefix(path, "~") {
		usr, err := user.Current()
		if err != nil {
			return "", err
		}
		return filepath.Join(usr.HomeDir, path[1:]), nil
	}

	return path, nil
}
