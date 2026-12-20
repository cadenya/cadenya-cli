# Changelog

## [1.7.0](https://github.com/cadenya/cadenya-cli/compare/v1.18.0...v1.7.0) (2026-12-20)


### ⚠ BREAKING CHANGES

* remove custom 'config apply' command ([#13](https://github.com/cadenya/cadenya-cli/issues/13))

### Features

* add agent pools and callable identity ([60d97d7](https://github.com/cadenya/cadenya-cli/commit/60d97d77357ebb27e0bec1876485782b196c1d29))
* add declarative variation assignments ([657c97c](https://github.com/cadenya/cadenya-cli/commit/657c97c92c3123fce22c1222d719c5597edacee5))
* add provider credentials and model management commands ([bb99b13](https://github.com/cadenya/cadenya-cli/commit/bb99b1397c8ac1de959ad414bb8c53c787c3360f))
* agent skills, scoped memory, config bundles for both, and the 1.12.0 Go SDK ([#77](https://github.com/cadenya/cadenya-cli/issues/77)) ([12935be](https://github.com/cadenya/cadenya-cli/commit/12935bec30f2d4ec466e4a454f54d663d9373a46))
* **api:** api update ([75ac885](https://github.com/cadenya/cadenya-cli/commit/75ac885b58747ed21ba09b3f521a85bd554bb00e))
* **api:** api update ([92de71b](https://github.com/cadenya/cadenya-cli/commit/92de71b2d91d80afa25bf7aaa46a0964e1710c2c))
* **api:** api update ([a9c8e4d](https://github.com/cadenya/cadenya-cli/commit/a9c8e4d6f319808eaf0d033437e581c5a7174879))
* **api:** api update ([b0622dd](https://github.com/cadenya/cadenya-cli/commit/b0622ddcb1ebb7b0f3d8419bcf1f9a25490bb229))
* **api:** api update ([455da69](https://github.com/cadenya/cadenya-cli/commit/455da69e2e7898ad1bf6ad4ed7651766a1cab288))
* **api:** api update ([4aaf992](https://github.com/cadenya/cadenya-cli/commit/4aaf9926a7f7d76b32b01c032d76dac8de787c9e))
* **api:** api update ([14a4d65](https://github.com/cadenya/cadenya-cli/commit/14a4d656d44517a8bc55b4313faed4e6a6e3575f))
* **api:** api update ([b02c9d7](https://github.com/cadenya/cadenya-cli/commit/b02c9d7eda3f1239cc89a9f4887a1efcd9fb557c))
* **api:** api update ([4737f20](https://github.com/cadenya/cadenya-cli/commit/4737f2088a5b1c004d9df1e22a2a22e47c55d9ae))
* **api:** api update ([8021eb8](https://github.com/cadenya/cadenya-cli/commit/8021eb81720298fae9eac4ae776a6c4271dbae3e))
* **api:** api update ([fe0ed65](https://github.com/cadenya/cadenya-cli/commit/fe0ed65f4d7204c3a0a294de6fe03a01907c5bb7))
* **api:** api update ([644e861](https://github.com/cadenya/cadenya-cli/commit/644e86168e2c144f5505236a95b45778d8d621dc))
* auth login, stored config defaults, and command schemas ([#38](https://github.com/cadenya/cadenya-cli/issues/38)) ([cb340bd](https://github.com/cadenya/cadenya-cli/commit/cb340bd5a8b7cc903a591dabe9c6a437aab2bc65))
* client tools, trusted endpoints, account API keys and streaming deltas ([#66](https://github.com/cadenya/cadenya-cli/issues/66)) ([068b9bb](https://github.com/cadenya/cadenya-cli/commit/068b9bb312f1229a4b76eaa723b3aee913637a3d))
* **cli:** flatten request-body fields into flags ([b06bde6](https://github.com/cadenya/cadenya-cli/commit/b06bde66462bdfa06938713d7d4c80590ec50d20))
* consume objective heartbeat SDK ([3a49bbe](https://github.com/cadenya/cadenya-cli/commit/3a49bbe3108718ee3dfb13741c34f6095b7c5cc7))
* expose variation assignment metadata ([29497a8](https://github.com/cadenya/cadenya-cli/commit/29497a8e93a6e98ccce59327340386e52cad6449))
* maintain CLI and integrate workspace configuration ([a293a39](https://github.com/cadenya/cadenya-cli/commit/a293a39a77c745d2330587f3da331e0ce4d98ccf))
* objective interrupts and queued actions, default workspace in whoami ([c086adb](https://github.com/cadenya/cadenya-cli/commit/c086adb6d4da2bffba38c1879738b2f9bd184d68))
* regenerate from spec with webhooks and discriminator overlays ([678dde0](https://github.com/cadenya/cadenya-cli/commit/678dde0601508ac6155df1354070319db2a5a41a))
* remote secret sources, cache clearing, and the 1.14.0 Go SDK ([#81](https://github.com/cadenya/cadenya-cli/issues/81)) ([882cf01](https://github.com/cadenya/cadenya-cli/commit/882cf012ca44ac758aa3994201c636d872121cd6))
* remove custom 'config apply' command ([#13](https://github.com/cadenya/cadenya-cli/issues/13)) ([f2f1eeb](https://github.com/cadenya/cadenya-cli/commit/f2f1eebc830f71a37148279ea9998144e790616f))
* require widget session identity and expose credentials ([#57](https://github.com/cadenya/cadenya-cli/issues/57)) ([1fd02cb](https://github.com/cadenya/cadenya-cli/commit/1fd02cb2f767576b36a57e9036430ca1119f8424))
* revisions commands and the 1.13.0 Go SDK ([#79](https://github.com/cadenya/cadenya-cli/issues/79)) ([bfe2103](https://github.com/cadenya/cadenya-cli/commit/bfe210305f3a3ab5cd3fe87d579d119dc28e84e4))
* sync SDKs to current API spec and add stlc promote/sync workflows ([1b230cd](https://github.com/cadenya/cadenya-cli/commit/1b230cde9aa4771776ca41130f293f80e4505da7))
* telemetry destinations, tracing context, and the 1.15.0 Go SDK ([#83](https://github.com/cadenya/cadenya-cli/issues/83)) ([27d0804](https://github.com/cadenya/cadenya-cli/commit/27d0804cd514e692eca4312fd28fa5b45372d2e6))
* temporary workspaces without an account (ENG-974) ([#68](https://github.com/cadenya/cadenya-cli/issues/68)) ([2ec7367](https://github.com/cadenya/cadenya-cli/commit/2ec73677bb27df172801f31b9c117baa926ac317))
* tool elicitations, MCP task timeout, sub-agent events, and the 1.11.0 Go SDK ([#75](https://github.com/cadenya/cadenya-cli/issues/75)) ([42493c7](https://github.com/cadenya/cadenya-cli/commit/42493c76a8945f9e6fcc758d004a4edf23f7ed6f))
* tool set rules, tool set sync, and the 1.10.0 Go SDK ([#73](https://github.com/cadenya/cadenya-cli/issues/73)) ([116dcdc](https://github.com/cadenya/cadenya-cli/commit/116dcdce71cf756d9331f7eed1ec61991c15eb9a))


### Bug Fixes

* explain refused workspace claims on auth login ([#70](https://github.com/cadenya/cadenya-cli/issues/70)) ([f6bda60](https://github.com/cadenya/cadenya-cli/commit/f6bda605b7396902c44b88a857c05b9901506d27))
* fetch the temporary workspace guide from cadenya.com/docs ([#71](https://github.com/cadenya/cadenya-cli/issues/71)) ([d51cfb1](https://github.com/cadenya/cadenya-cli/commit/d51cfb1ec09e14ea7e790cde845e4a5b2959300c))


### Chores

* align cadenya-go to v0.30.0 to match Stainless codegen ([a62ac1e](https://github.com/cadenya/cadenya-cli/commit/a62ac1e4daab24e408cfa3eac9e1fcecd06c57ba))
* assorted updates ([#41](https://github.com/cadenya/cadenya-cli/issues/41)) ([00f5f4f](https://github.com/cadenya/cadenya-cli/commit/00f5f4f0b5577453976a29d9cdab54cd303816cf))
* assorted updates ([#47](https://github.com/cadenya/cadenya-cli/issues/47)) ([a60ff15](https://github.com/cadenya/cadenya-cli/commit/a60ff15cbccb510ec7d97dcc0e867e4dbf4e92f9))
* **chocolatey:** Add a copyright element to the nuspec ([#65](https://github.com/cadenya/cadenya-cli/issues/65)) ([c6b79e3](https://github.com/cadenya/cadenya-cli/commit/c6b79e38c1dee2f75d358c3ea2bb8e77c25c048e))
* **internal:** codegen related update ([dd94be3](https://github.com/cadenya/cadenya-cli/commit/dd94be3cbb6f68529f2529c642e05c8c483672e7))
* **internal:** codegen related update ([c537ed6](https://github.com/cadenya/cadenya-cli/commit/c537ed67c0ebcc3836a71b402fd789016b27c15a))
* redact api-key headers in debug logs ([a968262](https://github.com/cadenya/cadenya-cli/commit/a968262afffb3f03d1081348075e4c1789e66094))
* release 1.4.0 ([1597c6e](https://github.com/cadenya/cadenya-cli/commit/1597c6e3d9ef2d2d810d6b12d32e7421928da7f1))
* release 1.5.0 ([b902c0d](https://github.com/cadenya/cadenya-cli/commit/b902c0d8239ebf32785c5be654fc8404d2b62219))


### Refactors

* **config:** drop canonical-id workarounds after server fixes ([#8](https://github.com/cadenya/cadenya-cli/issues/8)) ([494d34e](https://github.com/cadenya/cadenya-cli/commit/494d34e00cde23e032963342e1d5707cccd9592e))


### Build System

* **chocolatey:** point docsUrl at cadenya.com/docs ([#3](https://github.com/cadenya/cadenya-cli/issues/3)) ([cb340bd](https://github.com/cadenya/cadenya-cli/commit/cb340bd5a8b7cc903a591dabe9c6a437aab2bc65))
* goreleaser release pipeline (Homebrew, Chocolatey, macOS notarization) ([#1](https://github.com/cadenya/cadenya-cli/issues/1)) ([#34](https://github.com/cadenya/cadenya-cli/issues/34)) ([a9ffd4c](https://github.com/cadenya/cadenya-cli/commit/a9ffd4c2b380486072f87db1f10630547fe98d72))
* **homebrew:** drop the quarantine-stripping cask hook now that darwin builds are notarized ([#4](https://github.com/cadenya/cadenya-cli/issues/4)) ([cb340bd](https://github.com/cadenya/cadenya-cli/commit/cb340bd5a8b7cc903a591dabe9c6a437aab2bc65))
* make publish re-runs idempotent (replace existing release assets) ([#2](https://github.com/cadenya/cadenya-cli/issues/2)) ([#36](https://github.com/cadenya/cadenya-cli/issues/36)) ([a19d04a](https://github.com/cadenya/cadenya-cli/commit/a19d04a449b3eb1ad438219c594774f297133698))

## [1.18.0](https://github.com/cadenya/cadenya-cli/compare/v1.17.0...v1.18.0) (2026-12-20)


### Features

* telemetry destinations, tracing context, and the 1.15.0 Go SDK ([#83](https://github.com/cadenya/cadenya-cli/issues/83)) ([27d0804](https://github.com/cadenya/cadenya-cli/commit/27d0804cd514e692eca4312fd28fa5b45372d2e6))

## [1.17.0](https://github.com/cadenya/cadenya-cli/compare/v1.16.0...v1.17.0) (2026-12-14)


### Features

* remote secret sources, cache clearing, and the 1.14.0 Go SDK ([#81](https://github.com/cadenya/cadenya-cli/issues/81)) ([882cf01](https://github.com/cadenya/cadenya-cli/commit/882cf012ca44ac758aa3994201c636d872121cd6))

## [1.16.0](https://github.com/cadenya/cadenya-cli/compare/v1.15.0...v1.16.0) (2026-12-12)


### Features

* revisions commands and the 1.13.0 Go SDK ([#79](https://github.com/cadenya/cadenya-cli/issues/79)) ([bfe2103](https://github.com/cadenya/cadenya-cli/commit/bfe210305f3a3ab5cd3fe87d579d119dc28e84e4))

## [1.15.0](https://github.com/cadenya/cadenya-cli/compare/v1.14.0...v1.15.0) (2026-12-11)


### Features

* agent skills, scoped memory, config bundles for both, and the 1.12.0 Go SDK ([#77](https://github.com/cadenya/cadenya-cli/issues/77)) ([12935be](https://github.com/cadenya/cadenya-cli/commit/12935bec30f2d4ec466e4a454f54d663d9373a46))

## [1.14.0](https://github.com/cadenya/cadenya-cli/compare/v1.13.0...v1.14.0) (2026-12-08)


### Features

* tool elicitations, MCP task timeout, sub-agent events, and the 1.11.0 Go SDK ([#75](https://github.com/cadenya/cadenya-cli/issues/75)) ([42493c7](https://github.com/cadenya/cadenya-cli/commit/42493c76a8945f9e6fcc758d004a4edf23f7ed6f))

## [1.13.0](https://github.com/cadenya/cadenya-cli/compare/v1.12.1...v1.13.0) (2026-11-23)


### Features

* tool set rules, tool set sync, and the 1.10.0 Go SDK ([#73](https://github.com/cadenya/cadenya-cli/issues/73)) ([116dcdc](https://github.com/cadenya/cadenya-cli/commit/116dcdce71cf756d9331f7eed1ec61991c15eb9a))

## [1.12.1](https://github.com/cadenya/cadenya-cli/compare/v1.12.0...v1.12.1) (2026-11-08)


### Bug Fixes

* fetch the temporary workspace guide from cadenya.com/docs ([#71](https://github.com/cadenya/cadenya-cli/issues/71)) ([d51cfb1](https://github.com/cadenya/cadenya-cli/commit/d51cfb1ec09e14ea7e790cde845e4a5b2959300c))

## [1.12.0](https://github.com/cadenya/cadenya-cli/compare/v1.11.0...v1.12.0) (2026-11-08)


### Features

* temporary workspaces without an account (ENG-974) ([#68](https://github.com/cadenya/cadenya-cli/issues/68)) ([2ec7367](https://github.com/cadenya/cadenya-cli/commit/2ec73677bb27df172801f31b9c117baa926ac317))


### Bug Fixes

* explain refused workspace claims on auth login ([#70](https://github.com/cadenya/cadenya-cli/issues/70)) ([f6bda60](https://github.com/cadenya/cadenya-cli/commit/f6bda605b7396902c44b88a857c05b9901506d27))

## [1.11.0](https://github.com/cadenya/cadenya-cli/compare/v1.10.0...v1.11.0) (2026-10-28)


### Features

* client tools, trusted endpoints, account API keys and streaming deltas ([#66](https://github.com/cadenya/cadenya-cli/issues/66)) ([068b9bb](https://github.com/cadenya/cadenya-cli/commit/068b9bb312f1229a4b76eaa723b3aee913637a3d))


### Chores

* **chocolatey:** Add a copyright element to the nuspec ([#65](https://github.com/cadenya/cadenya-cli/issues/65)) ([c6b79e3](https://github.com/cadenya/cadenya-cli/commit/c6b79e38c1dee2f75d358c3ea2bb8e77c25c048e))

## [1.10.0](https://github.com/cadenya/cadenya-cli/compare/v1.9.0...v1.10.0) (2026-09-28)


### Features

* maintain CLI and integrate workspace configuration ([a293a39](https://github.com/cadenya/cadenya-cli/commit/a293a39a77c745d2330587f3da331e0ce4d98ccf))

## [1.9.0](https://github.com/cadenya/cadenya-cli/compare/v1.8.0...v1.9.0) (2026-09-28)


### Features

* objective interrupts and queued actions, default workspace in whoami ([c086adb](https://github.com/cadenya/cadenya-cli/commit/c086adb6d4da2bffba38c1879738b2f9bd184d68))

## [1.8.0](https://github.com/cadenya/cadenya-cli/compare/v1.7.0...v1.8.0) (2026-09-18)


### Features

* add agent pools and callable identity ([60d97d7](https://github.com/cadenya/cadenya-cli/commit/60d97d77357ebb27e0bec1876485782b196c1d29))

## [1.7.0](https://github.com/cadenya/cadenya-cli/compare/v1.6.0...v1.7.0) (2026-09-17)


### Features

* require widget session identity and expose credentials ([#57](https://github.com/cadenya/cadenya-cli/issues/57)) ([1fd02cb](https://github.com/cadenya/cadenya-cli/commit/1fd02cb2f767576b36a57e9036430ca1119f8424))

## [1.6.0](https://github.com/cadenya/cadenya-cli/compare/v1.5.0...v1.6.0) (2026-09-16)


### Features

* consume objective heartbeat SDK ([3a49bbe](https://github.com/cadenya/cadenya-cli/commit/3a49bbe3108718ee3dfb13741c34f6095b7c5cc7))

## [1.5.0](https://github.com/cadenya/cadenya-cli/compare/v1.4.0...v1.5.0) (2026-09-14)


### Features

* expose variation assignment metadata ([29497a8](https://github.com/cadenya/cadenya-cli/commit/29497a8e93a6e98ccce59327340386e52cad6449))

## [1.4.0](https://github.com/cadenya/cadenya-cli/compare/v1.3.0...v1.4.0) (2026-09-13)


### Features

* add declarative variation assignments ([657c97c](https://github.com/cadenya/cadenya-cli/commit/657c97c92c3123fce22c1222d719c5597edacee5))

## [1.3.0](https://github.com/cadenya/cadenya-cli/compare/v1.2.0...v1.3.0) (2026-09-09)


### Features

* add provider credentials and model management commands ([bb99b13](https://github.com/cadenya/cadenya-cli/commit/bb99b1397c8ac1de959ad414bb8c53c787c3360f))


### Chores

* assorted updates ([#47](https://github.com/cadenya/cadenya-cli/issues/47)) ([a60ff15](https://github.com/cadenya/cadenya-cli/commit/a60ff15cbccb510ec7d97dcc0e867e4dbf4e92f9))

## [1.2.0](https://github.com/cadenya/cadenya-cli/compare/v1.1.1...v1.2.0) (2026-08-28)


### Features

* **cli:** flatten request-body fields into flags ([b06bde6](https://github.com/cadenya/cadenya-cli/commit/b06bde66462bdfa06938713d7d4c80590ec50d20))

## [1.1.1](https://github.com/cadenya/cadenya-cli/compare/v1.1.0...v1.1.1) (2026-08-27)


### Chores

* assorted updates ([#41](https://github.com/cadenya/cadenya-cli/issues/41)) ([00f5f4f](https://github.com/cadenya/cadenya-cli/commit/00f5f4f0b5577453976a29d9cdab54cd303816cf))

## [1.1.0](https://github.com/cadenya/cadenya-cli/compare/v1.0.2...v1.1.0) (2026-08-26)


### Features

* auth login, stored config defaults, and command schemas ([#38](https://github.com/cadenya/cadenya-cli/issues/38)) ([cb340bd](https://github.com/cadenya/cadenya-cli/commit/cb340bd5a8b7cc903a591dabe9c6a437aab2bc65))


### Build System

* **chocolatey:** point docsUrl at cadenya.com/docs ([#3](https://github.com/cadenya/cadenya-cli/issues/3)) ([cb340bd](https://github.com/cadenya/cadenya-cli/commit/cb340bd5a8b7cc903a591dabe9c6a437aab2bc65))
* **homebrew:** drop the quarantine-stripping cask hook now that darwin builds are notarized ([#4](https://github.com/cadenya/cadenya-cli/issues/4)) ([cb340bd](https://github.com/cadenya/cadenya-cli/commit/cb340bd5a8b7cc903a591dabe9c6a437aab2bc65))

## [1.0.2](https://github.com/cadenya/cadenya-cli/compare/v1.0.1...v1.0.2) (2026-08-16)


### Build System

* make publish re-runs idempotent (replace existing release assets) ([#2](https://github.com/cadenya/cadenya-cli/issues/2)) ([#36](https://github.com/cadenya/cadenya-cli/issues/36)) ([a19d04a](https://github.com/cadenya/cadenya-cli/commit/a19d04a449b3eb1ad438219c594774f297133698))

## [1.0.1](https://github.com/cadenya/cadenya-cli/compare/v1.0.0...v1.0.1) (2026-08-16)


### Build System

* goreleaser release pipeline (Homebrew, Chocolatey, macOS notarization) ([#1](https://github.com/cadenya/cadenya-cli/issues/1)) ([#34](https://github.com/cadenya/cadenya-cli/issues/34)) ([a9ffd4c](https://github.com/cadenya/cadenya-cli/commit/a9ffd4c2b380486072f87db1f10630547fe98d72))

## 1.0.0

First redwood-generated release of the Cadenya SDK.
