# Zarv Go - Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.13.0] - 2026-12-28

### Added
- `pkg/shortid`: `New`, `Encode` and `IsValid` make and check the short ids a service shows a client in place of a counted id: a random UUID in 22 characters of an alphabet with no look-alike characters. The README has the PostgreSQL function that answers the same id, for a column default.

## [0.12.0] - 2026-12-22

### Added
- `pkg/contact`: `testdata/phone-cases.json` publishes the canonical `ParsePhone` cases (input, region, expected E.164 or error code) for implementations in other languages; `TestPhoneCases` keeps it in step with the Go code

## [0.11.0] - 2026-12-22

### Added
- `pkg/contact`: `ParsePhone(raw, region)` validates a phone of any country with libphonenumber metadata and returns E.164 (a `+` or `00` prefix wins over the region; `ErrNeedsRegion`, `ErrInvalidRegion`); `PhoneRegion` returns the region of an E.164 number; `Email` converts a Unicode domain to punycode; `Phone` is deprecated in favor of `ParsePhone` (still Brazil-only for `pkg/pixkey`)

### Changed
- **Breaking** `pkg/ingestion`: `New` fails with `ErrInvalidConfig` when neither
  `Config.URL` nor `ZARV_INGESTION_URL` is set. The package carries no gateway
  address; every service declares it. The key stays optional and, empty, no
  `Authorization` is sent

### Added
- `pkg/vehicleid`: `Parse` recognizes and validates a license plate (old or Mercosur spelling, fifth character A to J), a VIN (17 characters, no I, O or Q) or a Renavam (check digit) and returns the canonical form; `CheckDigitValid` reports a VIN's check digit without refusing it
- `pkg/contact`: `Phone` validates a Brazilian number (area code in service, ninth digit) and returns it in E.164; `Email` validates the shape of an address
- `pkg/pixkey`: `Parse` classifies and validates a Pix key (CPF, CNPJ, phone, e-mail or random key)
- `pkg/place`: `PostalCode` validates a CEP and `ValidCoordinates` a latitude and longitude
- `pkg/ingestion`: `LegacyEvent` is the envelope producers sent to zarv-data-api's `/v1/ingestion` (domain, service, metadata beside the record); `Event()` turns it into the gateway's event exactly as the data-api did (table `<domain>_<service>` normalised, `id/providers` split by `metadata.provider` and `metadata.path`, CREATE/REPLACE/UPSERT translated, metadata kept as `event_metadata`), so a producer that leaves the data-api lands its rows in the same tables
- `pkg/ingestion`: client for the ingestion gateway. `New` validates
  `ZARV_INGESTION_URL` and `ZARV_INGESTION_KEY`; `Send` posts the gateway's
  body with the Bearer key, retries 503/5xx/429 and transport errors honoring
  `Retry-After`, and returns the gateway's refusals, a 202's included, as
  `RefusedError`
- Initial repository structure
- Middleware package with authentication and authorization
- Comprehensive documentation
- MIT License

### Changed
- Module name updated to follow Go conventions (github.com/zarvhq/zarv-go)

## [1.0.0] - 2026-02-07

### Added
- Authenticate middleware for Fiber applications
- AuthProfile struct and GetAuthProfile function
- Authorization helper methods (IsZarvAdmin, IsUserAdmin, IsViewer)
- Support for internal service requests
- Header-based authentication validation
