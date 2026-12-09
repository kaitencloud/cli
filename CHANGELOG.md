# Changelog

## [0.4.0](https://github.com/kaitencloud/cli/compare/v0.3.0...v0.4.0) (2026-12-09)


### Features

* combined entitlements and usage counted per resource ([#18](https://github.com/kaitencloud/cli/issues/18)) ([eadb79e](https://github.com/kaitencloud/cli/commit/eadb79ec41a84a2609785948f914ad079de5d3e0))
* write a release's notes when creating it ([#16](https://github.com/kaitencloud/cli/issues/16)) ([44a1787](https://github.com/kaitencloud/cli/commit/44a178751c58125f693861c940770a17287d0336))

## [0.3.0](https://github.com/kaitencloud/cli/compare/v0.2.0...v0.3.0) (2026-12-01)


### Features

* delete a service account and revoke its tokens ([#14](https://github.com/kaitencloud/cli/issues/14)) ([f6f3e90](https://github.com/kaitencloud/cli/commit/f6f3e90944f4ecd07693a4831db3b2f9322ab36a))
* set and remove individual instance metadata keys ([#13](https://github.com/kaitencloud/cli/issues/13)) ([483559b](https://github.com/kaitencloud/cli/commit/483559bb01ba077f39f5a8dedbcd46d98a866446))

## [0.2.0](https://github.com/kaitencloud/cli/compare/v0.1.0...v0.2.0) (2026-11-16)


### Features

* **ai:** dedicated AI credit control-plane commands ([#8](https://github.com/kaitencloud/cli/issues/8)) ([2ee93ab](https://github.com/kaitencloud/cli/commit/2ee93ab70b7d711b06bf34b23bf9d4f2420a6e74))
* **ai:** explain and refund AI charges from the CLI ([#11](https://github.com/kaitencloud/cli/issues/11)) ([62a03de](https://github.com/kaitencloud/cli/commit/62a03de7c8c429d0f85b152a8bc51c81d9d988e7))
* usage report transaction IDs, usage history and exports ([#3](https://github.com/kaitencloud/cli/issues/3)) ([933a4be](https://github.com/kaitencloud/cli/commit/933a4be92e12ba9170191251d6deb5d005fd8f05))

## 0.1.0 (2026-11-11)


### Features

* install scripts, Linux packages, a container image and automated releases ([e723f6b](https://github.com/kaitencloud/cli/commit/e723f6bc92548b62834947360a9513553582abf8))
* install scripts, Linux packages, Homebrew, Scoop and a container image ([8022007](https://github.com/kaitencloud/cli/commit/8022007b70ef16356dd65a28b72b427760eafc2c))
* **release:** cut releases from main with release-please ([3f8501f](https://github.com/kaitencloud/cli/commit/3f8501fcd00dfe62deda3ebfd8f7a77da3913ca3))


### Bug fixes

* drop three flags that were accepted and did nothing ([6fbc224](https://github.com/kaitencloud/cli/commit/6fbc22436a4cf0f67d4c1be33e9b687f04dfa0b4))
* keep an instance's metadata on an inline update ([d351b21](https://github.com/kaitencloud/cli/commit/d351b21a43390ce42fda1cc54173ca1051461d6a))
* keep on update what the update does not change ([314d9bb](https://github.com/kaitencloud/cli/commit/314d9bbbcb350730ab92699bf32f9d1dbc749ae9))
* offer --slug on update only where the API acts on it ([441d2b2](https://github.com/kaitencloud/cli/commit/441d2b2914b12347d454f57695aaa2c0889fab42))
* offer --slug on update only where the API acts on it ([4fe6d30](https://github.com/kaitencloud/cli/commit/4fe6d30489976233e81b0c4e1214c16d2872c428))
* offer --version on licenses update only, as a check ([8801766](https://github.com/kaitencloud/cli/commit/8801766febbe832c2c68d6798c60ab096b3c9bf7))
* print YAML output as the document JSON output prints ([0d411fb](https://github.com/kaitencloud/cli/commit/0d411fbb47a89665d3deb1b16c9e38f1b904c483))
* read YAML input as the JSON it stands for ([0cd9733](https://github.com/kaitencloud/cli/commit/0cd9733a95a8187e85a79b396ceaf0fa32cbd342))


### Build and dependencies

* **deps:** take sdk-go v0.1.0 ([96d5a6b](https://github.com/kaitencloud/cli/commit/96d5a6b32324c8cdbde02d1cfe9d47be6a493ae7))
