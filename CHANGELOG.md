# Changelog

## [1.2.2](https://github.com/ImOverlord/call-bell/compare/v1.2.1...v1.2.2) (2027-01-02)


### Bug Fixes

* add a timeout to outgoing notification requests ([#79](https://github.com/ImOverlord/call-bell/issues/79)) ([0395697](https://github.com/ImOverlord/call-bell/commit/039569796dd63c76016de6dafe6e9c42d1f817e2))
* escape Slack and Mattermost messages ([#80](https://github.com/ImOverlord/call-bell/issues/80)) ([7516784](https://github.com/ImOverlord/call-bell/commit/7516784892ecd49cdbec1e8616360001696eb7a0))
* reject /notify calls with an unknown or missing type ([#82](https://github.com/ImOverlord/call-bell/issues/82)) ([b4f7737](https://github.com/ImOverlord/call-bell/commit/b4f7737c9a975853f341e57d9e221f9c6ff8280e))
* show a visible error when a call fails ([#81](https://github.com/ImOverlord/call-bell/issues/81)) ([700fbaa](https://github.com/ImOverlord/call-bell/commit/700fbaa65359da0856fa15a9ff7ab2c3aa95a68b))

## [1.2.1](https://github.com/ImOverlord/call-bell/compare/v1.2.0...v1.2.1) (2027-01-01)


### Dependencies

* **deps:** update actions/checkout action to v7 ([#65](https://github.com/ImOverlord/call-bell/issues/65)) ([8838cef](https://github.com/ImOverlord/call-bell/commit/8838cef0f353870bf7ec36a1db72da0992334fb2))
* **deps:** update actions/setup-go action to v7 ([#66](https://github.com/ImOverlord/call-bell/issues/66)) ([037e80c](https://github.com/ImOverlord/call-bell/commit/037e80c977cf2320e81ff99e888fe6e1aab2b9f3))
* **deps:** update actions/stale action to v11 ([#67](https://github.com/ImOverlord/call-bell/issues/67)) ([16fc417](https://github.com/ImOverlord/call-bell/commit/16fc41717432aad6c4a5c8769aa43d7b14147a9a))
* **deps:** update dessant/lock-threads action to v6 ([#68](https://github.com/ImOverlord/call-bell/issues/68)) ([fd7bfe0](https://github.com/ImOverlord/call-bell/commit/fd7bfe08d8a7c3d57d98708baac409866408e309))
* **deps:** update docker/login-action action to v4 ([#69](https://github.com/ImOverlord/call-bell/issues/69)) ([f3c1e4a](https://github.com/ImOverlord/call-bell/commit/f3c1e4a7babad3a609693168c684ba0e82be85fb))
* **deps:** update docker/setup-buildx-action action to v4 ([#70](https://github.com/ImOverlord/call-bell/issues/70)) ([4915a2a](https://github.com/ImOverlord/call-bell/commit/4915a2aebbaa37b4f3fca521edcd6f7236f77bec))
* **deps:** update docker/setup-qemu-action action to v4 ([#71](https://github.com/ImOverlord/call-bell/issues/71)) ([535b66c](https://github.com/ImOverlord/call-bell/commit/535b66cfca56d51d8eca955f53061445770e6487))
* **deps:** update github/codeql-action action to v4 ([#72](https://github.com/ImOverlord/call-bell/issues/72)) ([60274a6](https://github.com/ImOverlord/call-bell/commit/60274a668440d5a9ee54b79db5818a3164bbb110))
* **deps:** update googleapis/release-please-action action to v5 ([#73](https://github.com/ImOverlord/call-bell/issues/73)) ([2475934](https://github.com/ImOverlord/call-bell/commit/2475934acb688500aa8affda3d917a3eda8a1f51))
* **deps:** update goreleaser/goreleaser-action action to v7 ([#74](https://github.com/ImOverlord/call-bell/issues/74)) ([e93a697](https://github.com/ImOverlord/call-bell/commit/e93a69739d073390580aaf3477983292efba0fcb))
* **deps:** update module github.com/caarlos0/env/v6 to v11 ([#75](https://github.com/ImOverlord/call-bell/issues/75)) ([f485695](https://github.com/ImOverlord/call-bell/commit/f485695bbe89d681e91138bef6f96aa7a2db7ab3))
* **deps:** update module github.com/labstack/echo-contrib to v0.50.1 ([#56](https://github.com/ImOverlord/call-bell/issues/56)) ([11a39e8](https://github.com/ImOverlord/call-bell/commit/11a39e8b3a05d16d6753a6d02fa3631b1f3e3936))
* **deps:** update module github.com/labstack/echo/v4 to v4.16.3 [security] ([#55](https://github.com/ImOverlord/call-bell/issues/55)) ([9a80819](https://github.com/ImOverlord/call-bell/commit/9a8081960aebd456fcde9f2b9743f0490980d8a8))
* **deps:** update module github.com/labstack/echo/v4 to v4.16.6 ([#61](https://github.com/ImOverlord/call-bell/issues/61)) ([b5f53d4](https://github.com/ImOverlord/call-bell/commit/b5f53d4b6d5746aa8c18d5d83aac6a1d70aa9766))
* **deps:** update module github.com/labstack/echo/v4 to v5 ([#78](https://github.com/ImOverlord/call-bell/issues/78)) ([c2574a8](https://github.com/ImOverlord/call-bell/commit/c2574a8723c386e7e26757e07ee448b7cf7ec0ba))
* **deps:** update module github.com/prometheus/client_golang to v1.25.0 ([#62](https://github.com/ImOverlord/call-bell/issues/62)) ([2bde9dc](https://github.com/ImOverlord/call-bell/commit/2bde9dc7d1f6323fe4ceeb90ae97912f0787dd1d))
* **deps:** update module github.com/rs/zerolog to v1.36.0 ([#63](https://github.com/ImOverlord/call-bell/issues/63)) ([8f2c938](https://github.com/ImOverlord/call-bell/commit/8f2c938c25572a82a3173e166ddd46694bf99619))
* **deps:** update module github.com/spf13/viper to v1.21.0 ([#64](https://github.com/ImOverlord/call-bell/issues/64)) ([0b399f6](https://github.com/ImOverlord/call-bell/commit/0b399f69ba9739d41547b11c8fa0090fa3b401a8))

## [1.2.0](https://github.com/ImOverlord/call-bell/compare/v1.1.0...v1.2.0) (2027-01-01)


### Features

* add chatto notification support ([#58](https://github.com/ImOverlord/call-bell/issues/58)) ([75ffaf0](https://github.com/ImOverlord/call-bell/commit/75ffaf05dac50f9fee4206dd93b9dea516badd55))
* allow each button to have its own responses file ([#53](https://github.com/ImOverlord/call-bell/issues/53)) ([e8a113a](https://github.com/ImOverlord/call-bell/commit/e8a113aabcb785a39fd03757d97ff77aa134e3a0))
* replace jokes package with file-based responses ([#52](https://github.com/ImOverlord/call-bell/issues/52)) ([96c5135](https://github.com/ImOverlord/call-bell/commit/96c51357104e11e1f150bc1932e36f37300e99d8))


### Bug Fixes

* buttons too small when there are few of them ([#50](https://github.com/ImOverlord/call-bell/issues/50)) ([047016f](https://github.com/ImOverlord/call-bell/commit/047016f39ab7c42666186ee96b6f4ffbad42a445))

## [1.1.0](https://github.com/ImOverlord/call-bell/compare/v1.0.0...v1.1.0) (2025-08-12)


### Features

* add ntfy notification support ([#6](https://github.com/ImOverlord/call-bell/issues/6)) ([5c54709](https://github.com/ImOverlord/call-bell/commit/5c54709fb7c311dc374efd8333b0cb1bfde78004))

## 1.0.0 (2025-04-30)


### Features

* setup base app([#1](https://github.com/ImOverlord/call-bell/issues/1)) ([c8aaf2d](https://github.com/ImOverlord/call-bell/commit/c8aaf2d18e47d21a72cd6a0f0822cad22664d131))
