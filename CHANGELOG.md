# Changelog

## [1.15.0](https://github.com/soerenschneider/sc-agent/compare/v1.14.0...v1.15.0) (2026-12-05)


### Features

* **config:** reject unknown configuration keys ([0317b62](https://github.com/soerenschneider/sc-agent/commit/0317b62752ddf0c77c033935934190810cc261d0))
* configure a single machine-wide age identity ([edd5dfc](https://github.com/soerenschneider/sc-agent/commit/edd5dfc7fc0840e0f31028c72ac6bb19c500ed6d))
* **http_replication:** support age decryption and gpg signature verification ([9447f46](https://github.com/soerenschneider/sc-agent/commit/9447f464d14318d4fb3f0902e8305a4d56a8db0d))
* **pki:** support generating private keys locally and signing CSRs ([55a3728](https://github.com/soerenschneider/sc-agent/commit/55a3728ea95521e420705b6970924692853393ee))
* **reboot_manager:** add network checker ([25f7a56](https://github.com/soerenschneider/sc-agent/commit/25f7a5655d38da07f1f85782e47f42832786be19))


### Bug Fixes

* **vault:** separate bootstrap errors from login errors ([82bb20a](https://github.com/soerenschneider/sc-agent/commit/82bb20ac85feda0b3feb5bb4722c4c9b92c4f03e))

## [1.14.0](https://github.com/soerenschneider/sc-agent/compare/v1.13.1...v1.14.0) (2026-10-25)


### Features

* add caller-facing error categories and return them via mqtt ([59cbd3e](https://github.com/soerenschneider/sc-agent/commit/59cbd3e4c8a8ff60a1691b11aafd58f5d06b349a))
* initial support for bootstrapping approle secret_ids ([e40aa5a](https://github.com/soerenschneider/sc-agent/commit/e40aa5ae02be52e7472f0a82773145e0493819f3))
* **mqtt:** add packages/updates topic and reuse http DTOs for responses ([1fcc964](https://github.com/soerenschneider/sc-agent/commit/1fcc964806890235e9844079573789eb27c8bb36))
* **nftables:** add elements to predefined nftables sets via http and mqtt ([ffdccfb](https://github.com/soerenschneider/sc-agent/commit/ffdccfb3d1d11b66173f2814e637ebd30db55c19))
* run in degraded mode when components fail to build ([30bb868](https://github.com/soerenschneider/sc-agent/commit/30bb8681301fe63bdd0bb9ee99e48c1583a27294))
* support go templates for secret syncing ([978fa4c](https://github.com/soerenschneider/sc-agent/commit/978fa4cb27a661f666e841f8ace9fb1ec58b1d5b))
* **vault:** add rotation-only clients that log in on demand ([e321bd0](https://github.com/soerenschneider/sc-agent/commit/e321bd0619c62fa33bdebb0aeedfdbfdd20e36e4))
* **vault:** retry logins indefinitely and start vault components per client ([71b6bd7](https://github.com/soerenschneider/sc-agent/commit/71b6bd79292501732f981d2f4415c72cec919151))


### Bug Fixes

* allow using identical kv2 path for multiple secret sync requests ([4eabe20](https://github.com/soerenschneider/sc-agent/commit/4eabe20adbf8adece9113d1540c8a2b96caa439d))
* **deps:** adapt to prometheus client_golang v1.25 and pin oapi-codegen's yaml dependencies ([d468dd7](https://github.com/soerenschneider/sc-agent/commit/d468dd77c84da67d0831bfc19d9bfaf74fb74780))
* **deps:** bump amqp091-go to v1.14.0 to fix CVEs ([930c081](https://github.com/soerenschneider/sc-agent/commit/930c081a9e5f536b089ab76c6cbcc1978370f01e))
* **deps:** bump oapi-codegen to v2.8.1 for kin-openapi v0.149.0 compatibility ([a973cd4](https://github.com/soerenschneider/sc-agent/commit/a973cd4ad830e75acd45f4aa788e485342f3e557))
* **openbao:** support openbao wrapped secrets ([65f8344](https://github.com/soerenschneider/sc-agent/commit/65f83440be77f277259f30298517361ddee67efa))
* **secret-replication:** sort env var keys and format non-string values ([a2fd522](https://github.com/soerenschneider/sc-agent/commit/a2fd5224621e8839cd0a696cb9789aa07852e0dc))
* **vault:** add role_name instead of assuming role_name equals role_id ([45524b1](https://github.com/soerenschneider/sc-agent/commit/45524b14bd53f4c918766be147a8a9df90142658))
* **vault:** fail closed if cidr resolvers fail when generating secret_ids ([33ba843](https://github.com/soerenschneider/sc-agent/commit/33ba843aa00f2e83ef4e1207f88b6cc13438dba6))
* **vault:** fix cidr resolvers for loopback, ipv6 and yaml config ([e2cfef6](https://github.com/soerenschneider/sc-agent/commit/e2cfef6b4d6dff12d16739acd2575fcf15cf6520))
* **vault:** retry transient bootstrap failures sooner ([fad06f0](https://github.com/soerenschneider/sc-agent/commit/fad06f0e473c7a688c727bd6e049036bc7715f56))
* **vault:** retry unwrapping approle secret_id after failed attempts ([133fda4](https://github.com/soerenschneider/sc-agent/commit/133fda45bc7072d7355f75f4322e7db6ce5be456))
* **vault:** use configured approle mount when listing secret_id accessors ([18c8157](https://github.com/soerenschneider/sc-agent/commit/18c815776471e400e0bb1bbb340b876cc79b5217))
* **vault:** verify token auth and respect TTL of non-renewable tokens ([61d13b6](https://github.com/soerenschneider/sc-agent/commit/61d13b64b70074811e410a9e7e1fdbcbda19142b))
* **vault:** write secret_id file atomically and destroy unused secret_ids ([c69bab7](https://github.com/soerenschneider/sc-agent/commit/c69bab7294c9d81823b1f09c728e8eae63504d2e))
* **vault:** write unwrapped secret_id atomically and for the configured owner ([6a1035a](https://github.com/soerenschneider/sc-agent/commit/6a1035a672f394ad2247f37cb152f58b13e21107))

## [1.13.1](https://github.com/soerenschneider/sc-agent/compare/v1.13.0...v1.13.1) (2026-01-26)


### Bug Fixes

* fix error check ([e90d0da](https://github.com/soerenschneider/sc-agent/commit/e90d0dadd94caf0cca2d7a7c4aec9501bc70a4c6))
* fix potential data race ([a6c70c9](https://github.com/soerenschneider/sc-agent/commit/a6c70c96f423e1014b0575b5be8a8d81274dc538))

## [1.13.0](https://github.com/soerenschneider/sc-agent/compare/v1.12.0...v1.13.0) (2025-10-28)


### Features

* dynamically resolve uids and gids ([c158e61](https://github.com/soerenschneider/sc-agent/commit/c158e6163efea0676a5a3367aa2e28128597a48e))
* if user / group can not be found, map to user root ([32d0466](https://github.com/soerenschneider/sc-agent/commit/32d04664c4e3dbd80733760c5661729822e88020))
* use controller-like loop to fix incorrect owner and permissions on configured files ([4fd193e](https://github.com/soerenschneider/sc-agent/commit/4fd193ec7c497966286f2db489f821d6d1cb90e4))


### Bug Fixes

* fix unreachable code ([110fb0e](https://github.com/soerenschneider/sc-agent/commit/110fb0e069211aa0f88ad1d9389940ccee600fed))

## [1.12.0](https://github.com/soerenschneider/sc-agent/compare/v1.11.0...v1.12.0) (2025-08-04)


### Features

* ability to define fall-back healthiness on continuous errors ([0a0dc4b](https://github.com/soerenschneider/sc-agent/commit/0a0dc4bd32c41839ae79ec4b6faef6f3d8cc2d7e))
* add 'component' logging key ([82ee667](https://github.com/soerenschneider/sc-agent/commit/82ee6677c88d62e820ad8c6c20d6efa245cd0a40))
* add 'dry-run' option for conditional-reboot ([85940ec](https://github.com/soerenschneider/sc-agent/commit/85940eccef29ab3d52e08b1add3eb61d506d24e3))
* add checker for required reboots based on os ([927ae91](https://github.com/soerenschneider/sc-agent/commit/927ae91652eb0fc34f3f9a0c6d90a7047902b0bc))
* add customizable validation for replication items ([5c60e64](https://github.com/soerenschneider/sc-agent/commit/5c60e6435d90964a62be71cc58eaa02c9c6c1a31))
* add feature to write full ca-chain to issued certs ([938747c](https://github.com/soerenschneider/sc-agent/commit/938747c7025e842435fd7fc22b53d35b064294da))
* add further metrics for http replication ([5e8ef76](https://github.com/soerenschneider/sc-agent/commit/5e8ef76eab4a5a2e6906360141f2a2c242d89635))
* add metrics for http replication errors ([f9375c3](https://github.com/soerenschneider/sc-agent/commit/f9375c3c614688e5f64917ce3ed1d965510fac03))
* allow writing replicated http items to multiple storage backends ([64fe211](https://github.com/soerenschneider/sc-agent/commit/64fe211f899cfbe048c84898efaaf97c8e34fb74))
* also build releases for arm7 ([e445b87](https://github.com/soerenschneider/sc-agent/commit/e445b87a27398a822bf5479ab05db5a097d5d43b))
* continuously check for available updates ([1f90f56](https://github.com/soerenschneider/sc-agent/commit/1f90f56db2832b82d31f6d6cb6addb197417cd63))
* dynamically load tls certificates ([700c624](https://github.com/soerenschneider/sc-agent/commit/700c6247afc37693e573067c9e284546f33959e9))
* **http_replication:** notice when file has changed on disk outside of sc-agent ([a82b100](https://github.com/soerenschneider/sc-agent/commit/a82b1002cba906f3a9c2d901c926ce7068be273d))
* increase resilience by adding optional timeout for vault login ([7fbddba](https://github.com/soerenschneider/sc-agent/commit/7fbddba6fa47756939f398445a07eac298183eaa))
* initial support for gathering system info ([5d539d0](https://github.com/soerenschneider/sc-agent/commit/5d539d0598ef1bad81a1b6e76de8353d8e82bd1a))
* initial support for mqtt adapter ([8cb4ce8](https://github.com/soerenschneider/sc-agent/commit/8cb4ce8ee6bba613004e95e22e27628258fb0cf9))
* initial support for nats events ([eb60062](https://github.com/soerenschneider/sc-agent/commit/eb60062c44bd21cdac8b0d8fc3a4cbc012c5500e))
* make sure data is always written to newly added pki backends ([9e6f6b1](https://github.com/soerenschneider/sc-agent/commit/9e6f6b196f027974d0d13800f19369c5b6606da2))
* re-use storage backend to allow fine grained control over target file ([b3e2364](https://github.com/soerenschneider/sc-agent/commit/b3e23640d3498887deb5f23715308263a9cbe67b))
* **secret_replication:** notice when file has changed on disk outside of sc-agent ([c1d1999](https://github.com/soerenschneider/sc-agent/commit/c1d1999a2b8ed76ec8a446f5aa24eac2decf916e))
* support to change owner of secret_id file ([0f11744](https://github.com/soerenschneider/sc-agent/commit/0f11744a44e4d99eb4fc258006a050c94c58f4e0))
* use existing storage backends for secrets replication ([128b61f](https://github.com/soerenschneider/sc-agent/commit/128b61fce96eb1e14ff8bb88a01673363d2f3578))
* write full ca-chain ([aa76c92](https://github.com/soerenschneider/sc-agent/commit/aa76c924edf05008825352cfef7033b9e0f94d5d))


### Bug Fixes

* add missing package ([a4ce229](https://github.com/soerenschneider/sc-agent/commit/a4ce229619519b1b964a9a84f8ab3b56f9f04438))
* also write metric when reading existing certificate ([02f8128](https://github.com/soerenschneider/sc-agent/commit/02f8128e2ff74c578f5cba5428518e4e71c5a725))
* context not being passed to reboot-manager ([85a6fd9](https://github.com/soerenschneider/sc-agent/commit/85a6fd942b8ace624baf81f8d2e0ce31d8552f8b))
* **deps:** bump github.com/caarlos0/env/v11 from 11.2.2 to 11.3.1 ([d9d0b9b](https://github.com/soerenschneider/sc-agent/commit/d9d0b9b19f057ad1b77e6d0634684966f9973aef))
* **deps:** bump github.com/caarlos0/env/v11 from 11.2.2 to 11.3.1 ([cac96fe](https://github.com/soerenschneider/sc-agent/commit/cac96fe6cd0bed52a90c41252c68407a89f775af))
* **deps:** bump github.com/getkin/kin-openapi from 0.127.0 to 0.128.0 ([92f3395](https://github.com/soerenschneider/sc-agent/commit/92f3395a60be6b98a22fc8e242da7b8cc3174087))
* **deps:** bump github.com/getkin/kin-openapi from 0.127.0 to 0.128.0 ([569c64c](https://github.com/soerenschneider/sc-agent/commit/569c64c7038291a2f9bb60c6595119af1aeae012))
* **deps:** bump github.com/getkin/kin-openapi from 0.128.0 to 0.131.0 ([59bd84f](https://github.com/soerenschneider/sc-agent/commit/59bd84f872cb749a5f9a185ac71df272a27dffbe))
* **deps:** bump github.com/getkin/kin-openapi from 0.128.0 to 0.131.0 ([364a8fa](https://github.com/soerenschneider/sc-agent/commit/364a8fa256b7bdf3e33b5c35cd38e9dc2ca46371))
* **deps:** bump github.com/go-jose/go-jose/v4 from 4.0.1 to 4.0.5 ([7440b79](https://github.com/soerenschneider/sc-agent/commit/7440b79aae9f6deb20e799d41e1c5c4412d03d7e))
* **deps:** bump github.com/go-jose/go-jose/v4 from 4.0.1 to 4.0.5 ([3c11d26](https://github.com/soerenschneider/sc-agent/commit/3c11d26dcb54c93739de09caa633da45b76f17d8))
* **deps:** bump github.com/go-playground/validator/v10 ([03e3505](https://github.com/soerenschneider/sc-agent/commit/03e3505433a7d0c0ee207aaa1509c7dcf060bcab))
* **deps:** bump github.com/go-playground/validator/v10 ([12e9543](https://github.com/soerenschneider/sc-agent/commit/12e9543ddb720182089df21d689dc87a281dc90d))
* **deps:** bump github.com/go-playground/validator/v10 ([982c293](https://github.com/soerenschneider/sc-agent/commit/982c293e7640c6fb9f1dce2065e5312e214194af))
* **deps:** bump github.com/go-playground/validator/v10 from 10.22.0 to 10.22.1 ([f27bd94](https://github.com/soerenschneider/sc-agent/commit/f27bd946a56be3266da51db99c2b262e0117e42d))
* **deps:** bump github.com/go-playground/validator/v10 from 10.22.1 to 10.23.0 ([e974418](https://github.com/soerenschneider/sc-agent/commit/e974418fd0d83298f92b91557bda65cb8aeb6e4f))
* **deps:** bump github.com/go-playground/validator/v10 from 10.23.0 to 10.26.0 ([db7bb7a](https://github.com/soerenschneider/sc-agent/commit/db7bb7af51f289cde49e348b82af2b9edc0b445b))
* **deps:** bump github.com/hashicorp/vault/api from 1.14.0 to 1.15.0 ([30a83fc](https://github.com/soerenschneider/sc-agent/commit/30a83fc547f8d80ddb016944be4ebe78b0c04e3f))
* **deps:** bump github.com/hashicorp/vault/api from 1.14.0 to 1.15.0 ([d2a52c0](https://github.com/soerenschneider/sc-agent/commit/d2a52c05ff6e69b8e4ef857e168543a605c594bb))
* **deps:** bump github.com/hashicorp/vault/api from 1.15.0 to 1.16.0 ([923546e](https://github.com/soerenschneider/sc-agent/commit/923546e89659a55be21190a3456cdbd7dde19517))
* **deps:** bump github.com/hashicorp/vault/api from 1.15.0 to 1.16.0 ([ec9780c](https://github.com/soerenschneider/sc-agent/commit/ec9780c03f99bf07629982c240e08bf007c8741e))
* **deps:** bump github.com/oapi-codegen/oapi-codegen/v2 ([df2a521](https://github.com/soerenschneider/sc-agent/commit/df2a5217cfc80b2038132be75ea0334638605b3b))
* **deps:** bump github.com/oapi-codegen/oapi-codegen/v2 from 2.3.0 to 2.4.1 ([3bd8bb1](https://github.com/soerenschneider/sc-agent/commit/3bd8bb1c5ea214edcf455882a2139dfbcfcd81fe))
* **deps:** bump github.com/prometheus-community/pro-bing ([ee451a7](https://github.com/soerenschneider/sc-agent/commit/ee451a7ba2209ed6c25378e7eb705ba2e6ec9ee7))
* **deps:** bump github.com/prometheus-community/pro-bing ([d4c5217](https://github.com/soerenschneider/sc-agent/commit/d4c52178ced38c5cb07b175db80584712e072ecb))
* **deps:** bump github.com/prometheus-community/pro-bing from 0.4.1 to 0.6.1 ([955c402](https://github.com/soerenschneider/sc-agent/commit/955c402f24ca1779e309cb5d06447cde2d0d57b5))
* **deps:** bump github.com/prometheus-community/pro-bing from 0.6.1 to 0.7.0 ([fd8d422](https://github.com/soerenschneider/sc-agent/commit/fd8d4221ad1841f8750f4a6983d1dfa596d1126d))
* **deps:** bump github.com/prometheus/client_golang ([31a22ea](https://github.com/soerenschneider/sc-agent/commit/31a22ea4ae76f8537742a860703a7c2392e4c72c))
* **deps:** bump github.com/prometheus/client_golang ([d71cd73](https://github.com/soerenschneider/sc-agent/commit/d71cd73b9443b13b0931b25e87ea048ca874454d))
* **deps:** bump github.com/prometheus/client_golang ([2202269](https://github.com/soerenschneider/sc-agent/commit/22022699cce8684fd4095dcd2fc7cfa85053090f))
* **deps:** bump github.com/prometheus/client_golang ([d5b11ed](https://github.com/soerenschneider/sc-agent/commit/d5b11ed952311cb54a388fb177aad9c2d8b9df0d))
* **deps:** bump github.com/prometheus/client_golang ([ea70ab9](https://github.com/soerenschneider/sc-agent/commit/ea70ab95be093ebd646ba952a09342539f224fa1))
* **deps:** bump github.com/prometheus/client_golang ([78815be](https://github.com/soerenschneider/sc-agent/commit/78815bec119f34128f9379cda89eef6201f95d1b))
* **deps:** bump github.com/prometheus/client_golang from 1.20.0 to 1.20.1 ([e7d2626](https://github.com/soerenschneider/sc-agent/commit/e7d26267fa9e996aa5f24feae0914f85a13d71bf))
* **deps:** bump github.com/prometheus/client_golang from 1.20.1 to 1.20.2 ([0c9d742](https://github.com/soerenschneider/sc-agent/commit/0c9d742796edb8710e2a2252e2e55d4faacc53ce))
* **deps:** bump github.com/prometheus/client_golang from 1.20.2 to 1.20.3 ([cd08fec](https://github.com/soerenschneider/sc-agent/commit/cd08feced3f6b3a2ad0e56a978d4c5d74dfe71b3))
* **deps:** bump github.com/prometheus/client_golang from 1.20.3 to 1.20.4 ([ea8993a](https://github.com/soerenschneider/sc-agent/commit/ea8993a5cf23997c3fd6312a91f72f8f08e82b54))
* **deps:** bump github.com/prometheus/client_golang from 1.20.4 to 1.20.5 ([8eea385](https://github.com/soerenschneider/sc-agent/commit/8eea385b77a9f8b60d1be984f492eff48546393c))
* **deps:** bump github.com/prometheus/client_golang from 1.20.5 to 1.22.0 ([360f74b](https://github.com/soerenschneider/sc-agent/commit/360f74b7c5507a1c894c5f6343f08e7b0478978d))
* **deps:** bump github.com/prometheus/common from 0.55.0 to 0.57.0 ([c34a6e1](https://github.com/soerenschneider/sc-agent/commit/c34a6e1726b0b0fb8853ecaebe003db2c4614e67))
* **deps:** bump github.com/prometheus/common from 0.55.0 to 0.57.0 ([9db5770](https://github.com/soerenschneider/sc-agent/commit/9db5770c869915c96e0045a8039f1637bfc744ca))
* **deps:** bump github.com/prometheus/common from 0.57.0 to 0.59.1 ([1003ec9](https://github.com/soerenschneider/sc-agent/commit/1003ec9f12259cade09e027a0b11547ab64fbd84))
* **deps:** bump github.com/prometheus/common from 0.57.0 to 0.59.1 ([9e8395e](https://github.com/soerenschneider/sc-agent/commit/9e8395ef65f7ccacd766f568a5634a6569220a3e))
* **deps:** bump github.com/prometheus/common from 0.59.1 to 0.60.0 ([04aeecb](https://github.com/soerenschneider/sc-agent/commit/04aeecbe15de9c883f2af758efa45d67c04935cb))
* **deps:** bump github.com/prometheus/common from 0.59.1 to 0.60.0 ([2ec432e](https://github.com/soerenschneider/sc-agent/commit/2ec432e737ee562f06c849c343536e4cc67839ee))
* **deps:** bump github.com/prometheus/common from 0.60.0 to 0.60.1 ([d63c6ce](https://github.com/soerenschneider/sc-agent/commit/d63c6ce71c4a973e74627726ada6fb7ca4fddcac))
* **deps:** bump github.com/prometheus/common from 0.60.0 to 0.60.1 ([ff808d3](https://github.com/soerenschneider/sc-agent/commit/ff808d328b2f23de6c8c9e09b6308829175b0d3b))
* **deps:** bump github.com/prometheus/common from 0.60.1 to 0.62.0 ([7a00553](https://github.com/soerenschneider/sc-agent/commit/7a005536ce95bf2df89f73bee4e77ee8e51b107e))
* **deps:** bump github.com/prometheus/common from 0.60.1 to 0.62.0 ([9fd6ab8](https://github.com/soerenschneider/sc-agent/commit/9fd6ab8b80f7007d4cd7949d3bd09e7a0da7cb6c))
* **deps:** bump github.com/prometheus/common from 0.62.0 to 0.63.0 ([8fd2081](https://github.com/soerenschneider/sc-agent/commit/8fd2081d1129d908f6ee132649c02205065bf34e))
* **deps:** bump github.com/prometheus/common from 0.62.0 to 0.63.0 ([4a4c2ef](https://github.com/soerenschneider/sc-agent/commit/4a4c2ef182032dee65f362d08ef911c44262bc50))
* **deps:** bump github.com/rs/zerolog from 1.33.0 to 1.34.0 ([60e3f73](https://github.com/soerenschneider/sc-agent/commit/60e3f73112acf75950e890931f83f3dd78ee4cd4))
* **deps:** bump github.com/rs/zerolog from 1.33.0 to 1.34.0 ([c379984](https://github.com/soerenschneider/sc-agent/commit/c379984f566b4c789b948de1d8a37a4f186705a6))
* **deps:** bump github.com/spf13/afero from 1.11.0 to 1.14.0 ([17f2044](https://github.com/soerenschneider/sc-agent/commit/17f20444b082b8e553c6a2a0fcb5cbaf60bf9c72))
* **deps:** bump github.com/spf13/afero from 1.11.0 to 1.14.0 ([fce66d9](https://github.com/soerenschneider/sc-agent/commit/fce66d90a49f7bfc0e091514ad8f6300d7fbf290))
* **deps:** bump github.com/zcalusic/sysinfo from 1.1.2 to 1.1.3 ([273f24e](https://github.com/soerenschneider/sc-agent/commit/273f24edc026ee847f8598ceaaed3502494c268e))
* **deps:** bump github.com/zcalusic/sysinfo from 1.1.2 to 1.1.3 ([0a710d7](https://github.com/soerenschneider/sc-agent/commit/0a710d7900b51b986dcf0262cb2c4685923bfee7))
* **deps:** bump golang from 1.23.0 to 1.23.1 ([96bb6df](https://github.com/soerenschneider/sc-agent/commit/96bb6df372efea439fd5710d95312c4a033663de))
* **deps:** bump golang from 1.23.0 to 1.23.1 ([69b627e](https://github.com/soerenschneider/sc-agent/commit/69b627e91f37db4fae3f3d572f28d0d162779f13))
* **deps:** bump golang from 1.23.1 to 1.23.2 ([862d497](https://github.com/soerenschneider/sc-agent/commit/862d4977f83565e4df76998c9060a3e6d3918622))
* **deps:** bump golang from 1.23.1 to 1.23.2 ([2609da1](https://github.com/soerenschneider/sc-agent/commit/2609da18469d5f93b25b51eeff1738e9683f172a))
* **deps:** bump golang from 1.23.2 to 1.23.4 ([b9a0f88](https://github.com/soerenschneider/sc-agent/commit/b9a0f88e13ec339a27190081d9c3eb4defb58bf5))
* **deps:** bump golang from 1.23.2 to 1.23.4 ([45c7064](https://github.com/soerenschneider/sc-agent/commit/45c7064617d732a3bfd5578f9e98c11b987bac11))
* **deps:** bump golang from 1.23.4 to 1.24.0 ([154905d](https://github.com/soerenschneider/sc-agent/commit/154905d7efe7c976f24f1d86b08aa24d5001e438))
* **deps:** bump golang from 1.23.4 to 1.24.0 ([5714c8d](https://github.com/soerenschneider/sc-agent/commit/5714c8d87046fecb6fe1125b47628bca6ee34a23))
* **deps:** bump golang from 1.24.0 to 1.24.2 ([09fac07](https://github.com/soerenschneider/sc-agent/commit/09fac0726505f8be80e629308620b808d468a94e))
* **deps:** bump golang from 1.24.0 to 1.24.2 ([f9c8c32](https://github.com/soerenschneider/sc-agent/commit/f9c8c3251b7df6de84b655b075a132f90360c13b))
* **deps:** bump golang.org/x/crypto from 0.26.0 to 0.27.0 ([de10f26](https://github.com/soerenschneider/sc-agent/commit/de10f268fe6dc7148cd4cc33e1ff917f0e47897a))
* **deps:** bump golang.org/x/crypto from 0.26.0 to 0.27.0 ([1b0be87](https://github.com/soerenschneider/sc-agent/commit/1b0be8762733f59488cdd297e99d34d2719884a6))
* **deps:** bump golang.org/x/crypto from 0.27.0 to 0.28.0 ([a5c96f3](https://github.com/soerenschneider/sc-agent/commit/a5c96f34bb89a23187b349ac1789bcef671555b8))
* **deps:** bump golang.org/x/crypto from 0.27.0 to 0.28.0 ([4206e4f](https://github.com/soerenschneider/sc-agent/commit/4206e4fb05356a9d18daa2f04bd4ff4579962905))
* **deps:** bump golang.org/x/crypto from 0.28.0 to 0.33.0 ([1a5940d](https://github.com/soerenschneider/sc-agent/commit/1a5940d2991de0d33dbf9bbe32c7c86eecfd2a28))
* **deps:** bump golang.org/x/crypto from 0.28.0 to 0.33.0 ([911ce06](https://github.com/soerenschneider/sc-agent/commit/911ce06512c21aca9eb6d27100bf4a8fe0ca0010))
* **deps:** bump golang.org/x/crypto from 0.33.0 to 0.37.0 ([7423f58](https://github.com/soerenschneider/sc-agent/commit/7423f58af7ce6f1e3d1a60c296bd1f5a75eaf016))
* **deps:** bump golang.org/x/crypto from 0.33.0 to 0.37.0 ([ef69378](https://github.com/soerenschneider/sc-agent/commit/ef693784e577083f40373e325e9c9c5fe545ccc6))
* **deps:** bump golang.org/x/net from 0.34.0 to 0.36.0 ([edf4958](https://github.com/soerenschneider/sc-agent/commit/edf4958bc0aea503ce1aea3df6642c400cc71cc5))
* **deps:** bump golang.org/x/net from 0.34.0 to 0.36.0 ([64aaa88](https://github.com/soerenschneider/sc-agent/commit/64aaa88d60933e0f30212d2b3385c4781c55093d))
* **deps:** bump golang.org/x/term from 0.23.0 to 0.24.0 ([ebed41f](https://github.com/soerenschneider/sc-agent/commit/ebed41fc46ceb5905e0771165db0debfb703add7))
* **deps:** bump golang.org/x/term from 0.23.0 to 0.24.0 ([8aec0e6](https://github.com/soerenschneider/sc-agent/commit/8aec0e665632b9ad4ed4027f705332637e8bf787))
* **deps:** bump golang.org/x/term from 0.24.0 to 0.25.0 ([a4c20c3](https://github.com/soerenschneider/sc-agent/commit/a4c20c3ace6bd21297d981031393682837cdaf03))
* **deps:** bump golang.org/x/term from 0.24.0 to 0.25.0 ([aa02d59](https://github.com/soerenschneider/sc-agent/commit/aa02d59dc099594932991de9f29fad31cfc836c5))
* **deps:** bump golang.org/x/term from 0.25.0 to 0.28.0 ([df30611](https://github.com/soerenschneider/sc-agent/commit/df30611bca5a165b07d98ad6f45184ce4b25a437))
* **deps:** bump golang.org/x/term from 0.25.0 to 0.28.0 ([5e87f77](https://github.com/soerenschneider/sc-agent/commit/5e87f778ed7471bce4270519d5b6ffffb42095d2))
* detect alma linux and rocky linux as RHEL derivate ([5025005](https://github.com/soerenschneider/sc-agent/commit/50250054cc6c585bca89b108d8ca6cc7a67b6775))
* detect ubuntu and raspbian as debian derivates ([be580a5](https://github.com/soerenschneider/sc-agent/commit/be580a50d1b4afe9e408eb69688540a53388c1d1))
* fix checks ([ae488ea](https://github.com/soerenschneider/sc-agent/commit/ae488ea90b05d2fca2006b9bd582964729717362))
* fix golangci linter issues ([9ec2c22](https://github.com/soerenschneider/sc-agent/commit/9ec2c22c882d9bb28ef4866b5a6c620c90b09323))
* fix lint issues ([8050d37](https://github.com/soerenschneider/sc-agent/commit/8050d37592f23699ab1e4d0ee117a19648da5808))
* fix metric help ([642eebb](https://github.com/soerenschneider/sc-agent/commit/642eebbd88e0e9b675d21619c071a84935d751e1))
* fix metric type ([e99a19f](https://github.com/soerenschneider/sc-agent/commit/e99a19f4c2498b9137f7f85f6c5bfe1341890238))
* fix timestamp metric ([fe582dc](https://github.com/soerenschneider/sc-agent/commit/fe582dcece64640466d98a1e861440d0974dcb44))
* **http_replication:** only proceed if response's status code is 2xx ([544ad13](https://github.com/soerenschneider/sc-agent/commit/544ad130d83d1f3e3a23090767a00adac5b518d6))
* **http_replication:** only replicate item if response is not empty ([3ee51d8](https://github.com/soerenschneider/sc-agent/commit/3ee51d81bdf62caefe9bd52d40ba7c9778378efb))
* omitted 'dive' tag lead to items not being validated ([7f6a6d0](https://github.com/soerenschneider/sc-agent/commit/7f6a6d0569f1d6dbd6e11b8c74d3f86d3b524997))
* only build packages service by default if on a supported distribution ([a5226a0](https://github.com/soerenschneider/sc-agent/commit/a5226a086196cb53e3785187d8b5c26f59b9f13e))
* prevent newly added destinations not being written to ([f6d1117](https://github.com/soerenschneider/sc-agent/commit/f6d11174fe0783d153e298c46b0d5dadd7bbec99))
* remove 'required' tag from sha256sum ([e790257](https://github.com/soerenschneider/sc-agent/commit/e790257a7c523fee58cdc18ce4afc39b41ea4fa2))
* require cert, key and ca if tls_client_auth=true ([f3fbb59](https://github.com/soerenschneider/sc-agent/commit/f3fbb591d3fa3ea455bf0f52cb0a613bced5a61b))
* set tls min version to tls1.3 ([7b57d3e](https://github.com/soerenschneider/sc-agent/commit/7b57d3eeb79a6ecc9bcd7baf39faf74647b8cba2))
* trim strings before hashing ([14327d0](https://github.com/soerenschneider/sc-agent/commit/14327d0a94b24688ec033f15cce468361dd214fd))
* write metrics in case of file is already existent ([1ce18e1](https://github.com/soerenschneider/sc-agent/commit/1ce18e16622c0ddff6b09f1560ad34ee02f38f30))
* write to all backends ([b5cb9b9](https://github.com/soerenschneider/sc-agent/commit/b5cb9b9151206e3c95fed5b3390e9450296802f5))

## [1.11.0](https://github.com/soerenschneider/sc-agent/compare/v1.10.0...v1.11.0) (2025-08-04)


### Features

* add feature to write full ca-chain to issued certs ([938747c](https://github.com/soerenschneider/sc-agent/commit/938747c7025e842435fd7fc22b53d35b064294da))
* initial support for mqtt adapter ([8cb4ce8](https://github.com/soerenschneider/sc-agent/commit/8cb4ce8ee6bba613004e95e22e27628258fb0cf9))
* initial support for nats events ([eb60062](https://github.com/soerenschneider/sc-agent/commit/eb60062c44bd21cdac8b0d8fc3a4cbc012c5500e))
* support to change owner of secret_id file ([0f11744](https://github.com/soerenschneider/sc-agent/commit/0f11744a44e4d99eb4fc258006a050c94c58f4e0))
* write full ca-chain ([aa76c92](https://github.com/soerenschneider/sc-agent/commit/aa76c924edf05008825352cfef7033b9e0f94d5d))


### Bug Fixes

* add missing package ([a4ce229](https://github.com/soerenschneider/sc-agent/commit/a4ce229619519b1b964a9a84f8ab3b56f9f04438))
* fix golangci linter issues ([9ec2c22](https://github.com/soerenschneider/sc-agent/commit/9ec2c22c882d9bb28ef4866b5a6c620c90b09323))

## [1.10.0](https://github.com/soerenschneider/sc-agent/compare/v1.9.0...v1.10.0) (2025-04-16)


### Features

* add customizable validation for replication items ([5c60e64](https://github.com/soerenschneider/sc-agent/commit/5c60e6435d90964a62be71cc58eaa02c9c6c1a31))


### Bug Fixes

* **deps:** bump github.com/getkin/kin-openapi from 0.128.0 to 0.131.0 ([59bd84f](https://github.com/soerenschneider/sc-agent/commit/59bd84f872cb749a5f9a185ac71df272a27dffbe))
* **deps:** bump github.com/getkin/kin-openapi from 0.128.0 to 0.131.0 ([364a8fa](https://github.com/soerenschneider/sc-agent/commit/364a8fa256b7bdf3e33b5c35cd38e9dc2ca46371))
* **deps:** bump github.com/go-jose/go-jose/v4 from 4.0.1 to 4.0.5 ([7440b79](https://github.com/soerenschneider/sc-agent/commit/7440b79aae9f6deb20e799d41e1c5c4412d03d7e))
* **deps:** bump github.com/go-jose/go-jose/v4 from 4.0.1 to 4.0.5 ([3c11d26](https://github.com/soerenschneider/sc-agent/commit/3c11d26dcb54c93739de09caa633da45b76f17d8))
* **deps:** bump github.com/go-playground/validator/v10 ([03e3505](https://github.com/soerenschneider/sc-agent/commit/03e3505433a7d0c0ee207aaa1509c7dcf060bcab))
* **deps:** bump github.com/go-playground/validator/v10 from 10.23.0 to 10.26.0 ([db7bb7a](https://github.com/soerenschneider/sc-agent/commit/db7bb7af51f289cde49e348b82af2b9edc0b445b))
* **deps:** bump github.com/hashicorp/vault/api from 1.15.0 to 1.16.0 ([923546e](https://github.com/soerenschneider/sc-agent/commit/923546e89659a55be21190a3456cdbd7dde19517))
* **deps:** bump github.com/hashicorp/vault/api from 1.15.0 to 1.16.0 ([ec9780c](https://github.com/soerenschneider/sc-agent/commit/ec9780c03f99bf07629982c240e08bf007c8741e))
* **deps:** bump github.com/prometheus-community/pro-bing ([ee451a7](https://github.com/soerenschneider/sc-agent/commit/ee451a7ba2209ed6c25378e7eb705ba2e6ec9ee7))
* **deps:** bump github.com/prometheus-community/pro-bing from 0.6.1 to 0.7.0 ([fd8d422](https://github.com/soerenschneider/sc-agent/commit/fd8d4221ad1841f8750f4a6983d1dfa596d1126d))
* **deps:** bump github.com/prometheus/client_golang ([31a22ea](https://github.com/soerenschneider/sc-agent/commit/31a22ea4ae76f8537742a860703a7c2392e4c72c))
* **deps:** bump github.com/prometheus/client_golang from 1.20.5 to 1.22.0 ([360f74b](https://github.com/soerenschneider/sc-agent/commit/360f74b7c5507a1c894c5f6343f08e7b0478978d))
* **deps:** bump github.com/prometheus/common from 0.62.0 to 0.63.0 ([8fd2081](https://github.com/soerenschneider/sc-agent/commit/8fd2081d1129d908f6ee132649c02205065bf34e))
* **deps:** bump github.com/prometheus/common from 0.62.0 to 0.63.0 ([4a4c2ef](https://github.com/soerenschneider/sc-agent/commit/4a4c2ef182032dee65f362d08ef911c44262bc50))
* **deps:** bump github.com/rs/zerolog from 1.33.0 to 1.34.0 ([60e3f73](https://github.com/soerenschneider/sc-agent/commit/60e3f73112acf75950e890931f83f3dd78ee4cd4))
* **deps:** bump github.com/rs/zerolog from 1.33.0 to 1.34.0 ([c379984](https://github.com/soerenschneider/sc-agent/commit/c379984f566b4c789b948de1d8a37a4f186705a6))
* **deps:** bump github.com/spf13/afero from 1.11.0 to 1.14.0 ([17f2044](https://github.com/soerenschneider/sc-agent/commit/17f20444b082b8e553c6a2a0fcb5cbaf60bf9c72))
* **deps:** bump github.com/spf13/afero from 1.11.0 to 1.14.0 ([fce66d9](https://github.com/soerenschneider/sc-agent/commit/fce66d90a49f7bfc0e091514ad8f6300d7fbf290))
* **deps:** bump golang from 1.24.0 to 1.24.2 ([09fac07](https://github.com/soerenschneider/sc-agent/commit/09fac0726505f8be80e629308620b808d468a94e))
* **deps:** bump golang from 1.24.0 to 1.24.2 ([f9c8c32](https://github.com/soerenschneider/sc-agent/commit/f9c8c3251b7df6de84b655b075a132f90360c13b))
* **deps:** bump golang.org/x/crypto from 0.33.0 to 0.37.0 ([7423f58](https://github.com/soerenschneider/sc-agent/commit/7423f58af7ce6f1e3d1a60c296bd1f5a75eaf016))
* **deps:** bump golang.org/x/crypto from 0.33.0 to 0.37.0 ([ef69378](https://github.com/soerenschneider/sc-agent/commit/ef693784e577083f40373e325e9c9c5fe545ccc6))
* **deps:** bump golang.org/x/net from 0.34.0 to 0.36.0 ([edf4958](https://github.com/soerenschneider/sc-agent/commit/edf4958bc0aea503ce1aea3df6642c400cc71cc5))
* **deps:** bump golang.org/x/net from 0.34.0 to 0.36.0 ([64aaa88](https://github.com/soerenschneider/sc-agent/commit/64aaa88d60933e0f30212d2b3385c4781c55093d))
* fix timestamp metric ([fe582dc](https://github.com/soerenschneider/sc-agent/commit/fe582dcece64640466d98a1e861440d0974dcb44))

## [1.9.0](https://github.com/soerenschneider/sc-agent/compare/v1.8.0...v1.9.0) (2025-02-21)


### Features

* make sure data is always written to newly added pki backends ([9e6f6b1](https://github.com/soerenschneider/sc-agent/commit/9e6f6b196f027974d0d13800f19369c5b6606da2))


### Bug Fixes

* **deps:** bump github.com/caarlos0/env/v11 from 11.2.2 to 11.3.1 ([cac96fe](https://github.com/soerenschneider/sc-agent/commit/cac96fe6cd0bed52a90c41252c68407a89f775af))
* **deps:** bump github.com/go-playground/validator/v10 ([12e9543](https://github.com/soerenschneider/sc-agent/commit/12e9543ddb720182089df21d689dc87a281dc90d))
* **deps:** bump github.com/prometheus-community/pro-bing ([d4c5217](https://github.com/soerenschneider/sc-agent/commit/d4c52178ced38c5cb07b175db80584712e072ecb))
* **deps:** bump github.com/prometheus/common from 0.60.1 to 0.62.0 ([9fd6ab8](https://github.com/soerenschneider/sc-agent/commit/9fd6ab8b80f7007d4cd7949d3bd09e7a0da7cb6c))
* **deps:** bump github.com/zcalusic/sysinfo from 1.1.2 to 1.1.3 ([0a710d7](https://github.com/soerenschneider/sc-agent/commit/0a710d7900b51b986dcf0262cb2c4685923bfee7))
* **deps:** bump golang from 1.23.2 to 1.23.4 ([45c7064](https://github.com/soerenschneider/sc-agent/commit/45c7064617d732a3bfd5578f9e98c11b987bac11))
* **deps:** bump golang from 1.23.4 to 1.24.0 ([5714c8d](https://github.com/soerenschneider/sc-agent/commit/5714c8d87046fecb6fe1125b47628bca6ee34a23))
* **deps:** bump golang.org/x/crypto from 0.28.0 to 0.33.0 ([911ce06](https://github.com/soerenschneider/sc-agent/commit/911ce06512c21aca9eb6d27100bf4a8fe0ca0010))
* **deps:** bump golang.org/x/term from 0.25.0 to 0.28.0 ([5e87f77](https://github.com/soerenschneider/sc-agent/commit/5e87f778ed7471bce4270519d5b6ffffb42095d2))
* **http_replication:** only proceed if response's status code is 2xx ([544ad13](https://github.com/soerenschneider/sc-agent/commit/544ad130d83d1f3e3a23090767a00adac5b518d6))
* **http_replication:** only replicate item if response is not empty ([3ee51d8](https://github.com/soerenschneider/sc-agent/commit/3ee51d81bdf62caefe9bd52d40ba7c9778378efb))

## [1.8.0](https://github.com/soerenschneider/sc-agent/compare/v1.7.0...v1.8.0) (2024-11-08)


### Features

* **http_replication:** notice when file has changed on disk outside of sc-agent ([a82b100](https://github.com/soerenschneider/sc-agent/commit/a82b1002cba906f3a9c2d901c926ce7068be273d))
* **secret_replication:** notice when file has changed on disk outside of sc-agent ([c1d1999](https://github.com/soerenschneider/sc-agent/commit/c1d1999a2b8ed76ec8a446f5aa24eac2decf916e))


### Bug Fixes

* **deps:** bump github.com/prometheus/common from 0.60.0 to 0.60.1 ([ff808d3](https://github.com/soerenschneider/sc-agent/commit/ff808d328b2f23de6c8c9e09b6308829175b0d3b))
* fix lint issues ([8050d37](https://github.com/soerenschneider/sc-agent/commit/8050d37592f23699ab1e4d0ee117a19648da5808))

## [1.7.0](https://github.com/soerenschneider/sc-agent/compare/v1.6.0...v1.7.0) (2024-10-27)


### Features

* ability to define fall-back healthiness on continuous errors ([0a0dc4b](https://github.com/soerenschneider/sc-agent/commit/0a0dc4bd32c41839ae79ec4b6faef6f3d8cc2d7e))
* add 'component' logging key ([82ee667](https://github.com/soerenschneider/sc-agent/commit/82ee6677c88d62e820ad8c6c20d6efa245cd0a40))
* add 'dry-run' option for conditional-reboot ([85940ec](https://github.com/soerenschneider/sc-agent/commit/85940eccef29ab3d52e08b1add3eb61d506d24e3))


### Bug Fixes

* context not being passed to reboot-manager ([85a6fd9](https://github.com/soerenschneider/sc-agent/commit/85a6fd942b8ace624baf81f8d2e0ce31d8552f8b))
* **deps:** bump github.com/prometheus/client_golang ([d71cd73](https://github.com/soerenschneider/sc-agent/commit/d71cd73b9443b13b0931b25e87ea048ca874454d))

## [1.6.0](https://github.com/soerenschneider/sc-agent/compare/v1.5.2...v1.6.0) (2024-10-20)


### Features

* increase resilience by adding optional timeout for vault login ([7fbddba](https://github.com/soerenschneider/sc-agent/commit/7fbddba6fa47756939f398445a07eac298183eaa))

## [1.5.2](https://github.com/soerenschneider/sc-agent/compare/v1.5.1...v1.5.2) (2024-10-11)


### Bug Fixes

* detect ubuntu and raspbian as debian derivates ([be580a5](https://github.com/soerenschneider/sc-agent/commit/be580a50d1b4afe9e408eb69688540a53388c1d1))
* only build packages service by default if on a supported distribution ([a5226a0](https://github.com/soerenschneider/sc-agent/commit/a5226a086196cb53e3785187d8b5c26f59b9f13e))

## [1.5.1](https://github.com/soerenschneider/sc-agent/compare/v1.5.0...v1.5.1) (2024-10-11)


### Bug Fixes

* detect alma linux and rocky linux as RHEL derivate ([5025005](https://github.com/soerenschneider/sc-agent/commit/50250054cc6c585bca89b108d8ca6cc7a67b6775))

## [1.5.0](https://github.com/soerenschneider/sc-agent/compare/v1.4.0...v1.5.0) (2024-10-11)


### Features

* add checker for required reboots based on os ([927ae91](https://github.com/soerenschneider/sc-agent/commit/927ae91652eb0fc34f3f9a0c6d90a7047902b0bc))
* continuously check for available updates ([1f90f56](https://github.com/soerenschneider/sc-agent/commit/1f90f56db2832b82d31f6d6cb6addb197417cd63))
* initial support for gathering system info ([5d539d0](https://github.com/soerenschneider/sc-agent/commit/5d539d0598ef1bad81a1b6e76de8353d8e82bd1a))
* re-use storage backend to allow fine grained control over target file ([b3e2364](https://github.com/soerenschneider/sc-agent/commit/b3e23640d3498887deb5f23715308263a9cbe67b))
* use existing storage backends for secrets replication ([128b61f](https://github.com/soerenschneider/sc-agent/commit/128b61fce96eb1e14ff8bb88a01673363d2f3578))


### Bug Fixes

* **deps:** bump github.com/getkin/kin-openapi from 0.127.0 to 0.128.0 ([569c64c](https://github.com/soerenschneider/sc-agent/commit/569c64c7038291a2f9bb60c6595119af1aeae012))
* **deps:** bump github.com/prometheus/common from 0.59.1 to 0.60.0 ([2ec432e](https://github.com/soerenschneider/sc-agent/commit/2ec432e737ee562f06c849c343536e4cc67839ee))
* **deps:** bump golang from 1.23.1 to 1.23.2 ([2609da1](https://github.com/soerenschneider/sc-agent/commit/2609da18469d5f93b25b51eeff1738e9683f172a))
* **deps:** bump golang.org/x/crypto from 0.27.0 to 0.28.0 ([4206e4f](https://github.com/soerenschneider/sc-agent/commit/4206e4fb05356a9d18daa2f04bd4ff4579962905))
* **deps:** bump golang.org/x/term from 0.24.0 to 0.25.0 ([aa02d59](https://github.com/soerenschneider/sc-agent/commit/aa02d59dc099594932991de9f29fad31cfc836c5))
* prevent newly added destinations not being written to ([f6d1117](https://github.com/soerenschneider/sc-agent/commit/f6d11174fe0783d153e298c46b0d5dadd7bbec99))

## [1.4.0](https://github.com/soerenschneider/sc-agent/compare/v1.3.0...v1.4.0) (2024-10-04)


### Features

* also build releases for arm7 ([e445b87](https://github.com/soerenschneider/sc-agent/commit/e445b87a27398a822bf5479ab05db5a097d5d43b))

## [1.3.0](https://github.com/soerenschneider/sc-agent/compare/v1.2.0...v1.3.0) (2024-10-01)


### Features

* add further metrics for http replication ([5e8ef76](https://github.com/soerenschneider/sc-agent/commit/5e8ef76eab4a5a2e6906360141f2a2c242d89635))


### Bug Fixes

* fix metric help ([642eebb](https://github.com/soerenschneider/sc-agent/commit/642eebbd88e0e9b675d21619c071a84935d751e1))
* fix metric type ([e99a19f](https://github.com/soerenschneider/sc-agent/commit/e99a19f4c2498b9137f7f85f6c5bfe1341890238))
* write to all backends ([b5cb9b9](https://github.com/soerenschneider/sc-agent/commit/b5cb9b9151206e3c95fed5b3390e9450296802f5))

## [1.2.0](https://github.com/soerenschneider/sc-agent/compare/v1.1.0...v1.2.0) (2024-09-30)


### Features

* allow writing replicated http items to multiple storage backends ([64fe211](https://github.com/soerenschneider/sc-agent/commit/64fe211f899cfbe048c84898efaaf97c8e34fb74))


### Bug Fixes

* **deps:** bump github.com/go-playground/validator/v10 ([982c293](https://github.com/soerenschneider/sc-agent/commit/982c293e7640c6fb9f1dce2065e5312e214194af))
* **deps:** bump github.com/hashicorp/vault/api from 1.14.0 to 1.15.0 ([d2a52c0](https://github.com/soerenschneider/sc-agent/commit/d2a52c05ff6e69b8e4ef857e168543a605c594bb))
* **deps:** bump github.com/oapi-codegen/oapi-codegen/v2 ([df2a521](https://github.com/soerenschneider/sc-agent/commit/df2a5217cfc80b2038132be75ea0334638605b3b))
* **deps:** bump github.com/prometheus/client_golang ([2202269](https://github.com/soerenschneider/sc-agent/commit/22022699cce8684fd4095dcd2fc7cfa85053090f))
* omitted 'dive' tag lead to items not being validated ([7f6a6d0](https://github.com/soerenschneider/sc-agent/commit/7f6a6d0569f1d6dbd6e11b8c74d3f86d3b524997))
* remove 'required' tag from sha256sum ([e790257](https://github.com/soerenschneider/sc-agent/commit/e790257a7c523fee58cdc18ce4afc39b41ea4fa2))

## [1.1.0](https://github.com/soerenschneider/sc-agent/compare/v1.0.1...v1.1.0) (2024-09-11)


### Features

* add metrics for http replication errors ([f9375c3](https://github.com/soerenschneider/sc-agent/commit/f9375c3c614688e5f64917ce3ed1d965510fac03))


### Bug Fixes

* also write metric when reading existing certificate ([02f8128](https://github.com/soerenschneider/sc-agent/commit/02f8128e2ff74c578f5cba5428518e4e71c5a725))
* **deps:** bump github.com/prometheus/client_golang ([d5b11ed](https://github.com/soerenschneider/sc-agent/commit/d5b11ed952311cb54a388fb177aad9c2d8b9df0d))
* **deps:** bump github.com/prometheus/common from 0.57.0 to 0.59.1 ([9e8395e](https://github.com/soerenschneider/sc-agent/commit/9e8395ef65f7ccacd766f568a5634a6569220a3e))
* **deps:** bump golang from 1.23.0 to 1.23.1 ([69b627e](https://github.com/soerenschneider/sc-agent/commit/69b627e91f37db4fae3f3d572f28d0d162779f13))
* **deps:** bump golang.org/x/crypto from 0.26.0 to 0.27.0 ([1b0be87](https://github.com/soerenschneider/sc-agent/commit/1b0be8762733f59488cdd297e99d34d2719884a6))
* **deps:** bump golang.org/x/term from 0.23.0 to 0.24.0 ([8aec0e6](https://github.com/soerenschneider/sc-agent/commit/8aec0e665632b9ad4ed4027f705332637e8bf787))
* fix checks ([ae488ea](https://github.com/soerenschneider/sc-agent/commit/ae488ea90b05d2fca2006b9bd582964729717362))
* require cert, key and ca if tls_client_auth=true ([f3fbb59](https://github.com/soerenschneider/sc-agent/commit/f3fbb591d3fa3ea455bf0f52cb0a613bced5a61b))
* trim strings before hashing ([14327d0](https://github.com/soerenschneider/sc-agent/commit/14327d0a94b24688ec033f15cce468361dd214fd))
* write metrics in case of file is already existent ([1ce18e1](https://github.com/soerenschneider/sc-agent/commit/1ce18e16622c0ddff6b09f1560ad34ee02f38f30))

## [1.0.1](https://github.com/soerenschneider/sc-agent/compare/v1.0.0...v1.0.1) (2024-09-02)


### Bug Fixes

* **deps:** bump github.com/prometheus/client_golang ([ea70ab9](https://github.com/soerenschneider/sc-agent/commit/ea70ab95be093ebd646ba952a09342539f224fa1))
* **deps:** bump github.com/prometheus/common from 0.55.0 to 0.57.0 ([9db5770](https://github.com/soerenschneider/sc-agent/commit/9db5770c869915c96e0045a8039f1637bfc744ca))
* set tls min version to tls1.3 ([7b57d3e](https://github.com/soerenschneider/sc-agent/commit/7b57d3eeb79a6ecc9bcd7baf39faf74647b8cba2))

## 1.0.0 (2024-08-23)


### Features

* dynamically load tls certificates ([700c624](https://github.com/soerenschneider/sc-agent/commit/700c6247afc37693e573067c9e284546f33959e9))


### Bug Fixes

* **deps:** bump github.com/prometheus/client_golang ([78815be](https://github.com/soerenschneider/sc-agent/commit/78815bec119f34128f9379cda89eef6201f95d1b))

## [1.1.0](https://github.com/soerenschneider/sc-agent/compare/v1.0.0...v1.1.0) (2024-08-05)


### Features

* add flag to print version and exit ([ba7f0d2](https://github.com/soerenschneider/sc-agent/commit/ba7f0d2b16a2b4c5b310e8ef18dd6f3be7f96280))
* support reading multiple config files from a config dir ([568f4b0](https://github.com/soerenschneider/sc-agent/commit/568f4b066f3db7b2f94ca8588f625f657fb9d9b9))
* watch releases on github and check if the currently agent is outdated ([1f9b665](https://github.com/soerenschneider/sc-agent/commit/1f9b66593f21efdb28b24ab7128f6303b0907157))

## 1.0.0 (2024-08-04)


### Bug Fixes

* **deps:** bump github.com/caarlos0/env/v11 from 11.1.0 to 11.2.0 ([0ec0a5c](https://github.com/soerenschneider/sc-agent/commit/0ec0a5cff9d6c5ce883f4cc7dfd88c1087259a68))
* **deps:** bump github.com/prometheus-community/pro-bing ([70ef057](https://github.com/soerenschneider/sc-agent/commit/70ef0578738620bb092c4158e355ed2ebfa1efa6))
* **deps:** bump github.com/prometheus/common from 0.54.0 to 0.55.0 ([af86d99](https://github.com/soerenschneider/sc-agent/commit/af86d9942a9e36c089f34c05b47cfa84be85957c))
* **deps:** bump github.com/rabbitmq/amqp091-go from 1.9.0 to 1.10.0 ([c909fd1](https://github.com/soerenschneider/sc-agent/commit/c909fd191845bc871af247bf125a6c02f7a5f41a))
* **deps:** bump golang.org/x/term from 0.20.0 to 0.22.0 ([d7b166d](https://github.com/soerenschneider/sc-agent/commit/d7b166d373ec9ee14191d1fa6039c7f23cec94f9))
