# Changelog
All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/)
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.3.11] - 2026-12-07

### Changed
- `cyberark_sync_policy`: reading or importing a sync policy no longer makes a second call to the secret store filters endpoint. The Safe name and type come from the sync policy response only.

### Deprecated
- The provider is deprecated and will no longer be supported after June 1, 2027. A warning is now emitted when the provider is configured, pointing to the `cyberark/idsec` provider and to the migration guides for Privilege Cloud and PAM-SH.

## [0.3.10] - 2026-11-17

### Security
- Updated Go to 1.27.3.
- Updated terraform-plugin-docs to v0.25.0.
- Updated hc-install to v0.10.0.
- Updated terraform-plugin-testing to v1.16.0.
- Updated terraform-plugin-framework to v1.19.0.

### Fixed
- `cyberark_sync_policy`: reading or importing a sync policy now takes the Safe name and type from the policy response, and fails with a "Sync policy filter not ready" error, instead of crashing the provider, when the policy has no filter yet.

## [0.3.9] - 2025-01-22

### Changed
- Secret Stores & Sync Policies CREATE: Removed name-uniqueness checks to align with Secrets Hub API behavior, allowing duplicate secret store and sync policy names.

## [0.3.8] - 2025-11-03

### Changed
- Updated Go version to 1.25.3 (CONJSE-2067)

### Added
- Added `close-stale.yml` GitHub workflow

## [0.3.7] - 2025-10-14
### Fixed
- Fixed issues with Import, Update, Delete (Destroy) operations for PAM Self-Hosted
- Corrected documentation inaccuracies related to PAM Self-Hosted

### Added
- Possibility to use PAM Self-Hosted as a standalone provider without the need for SecretsHub provider definition.

## [0.3.4] - 2025-09-08
### Added
- Support for Azure Federation Identity Authentication for Azure Secrets Store

## [0.3.3] - 2025-08-22

### Fixed
- Fixed issue with computed `retention` value interfering with usage of `retention_version` in safes
- Fixed Sync Policy `transformation` attribute default behavior

### Added
- Added support for the `connector_pool_id` attribute in the `azure_secret_store` resource
- Added the `SecretStoreState` resource to allow users to enable or disable a secret store
- Added support for GCP Secretstore with full CRUD operations and Import functionality.

### Fixed
- Removed sync policy update support in Terraform (CyberArk SecretsHub limitation).
- Made the transformation parameter optional.
- Updated README to clarify sync policy update limitations.
- Regenerated documentation to reflect the latest code changes.

## [0.3.2] - 2025-04-30

### Fixed
- Fix bug where Read and Destroy operations could fail if nested resource attributes were not set

## [0.3.1] - 2025-04-23

### Fixed
- Provide error messages from the API back to the user
- Make `retention` and `purge` fields for safes `computed` so the API can provide default values if they are not user-provided
- Safe resource update should look at safe members in the plan, not the existing state
- Handle removing or adding the optional `address` property when updating an account
- Fix crash when debug logging is enabled

## [0.3.0] - 2025-04-11

### Added
- Added support for Import, Update, Delete (Destroy) operations for all supported resources
- Removed Secretstore scan after AWS/Azure Secretstore creation to avoid conflicts
- Upgraded Go to 1.23 to resolve gocovmerge dependency issues

## [0.2.2] - 2024-11-22

### Added
- Made the SecretNameInSecretStore parameter optional for PAM accounts

## [0.2.1] - 2024-10-24

### Added
- Updated the README indicating support for PAM Self-Hosted

## [0.2.0] - 2024-10-09

### Added
- Updated the references as per repo name
- Support for PAM Self-Hosted

## [0.1.1] - 2024-09-16

### Added
- Acceptance Testing
- Automated Testing
- Updated the README

## [0.1.0] - 2023-05-19

### Added
- Initial release
