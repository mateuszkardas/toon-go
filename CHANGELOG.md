# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.1.0] - 2025-11-03
### Added
- Initial preview release of the Go implementation of TOON (Token-Oriented Object Notation)
- Encoding support for primitives, objects, nested objects, arrays (primitive, tabular, list formats)
- Decoding support with strict validation mode
- Struct encoding respecting `json` tags
- Customization options: indentation, delimiters (comma / pipe / tab), optional length marker
- Tabular array optimization (single header + rows)
- Examples in `examples/` directory (simple object, tabular array, nested structure, custom options, round‑trip)
- Validation utilities and comprehensive test coverage
- Detailed README with usage and format explanation

### Notes
- This is a preview (`v0.x`) release; the public API may still evolve before `v1.0.0`.
- Feedback and issues are very welcome—this is the first published version.

[0.1.0]: https://github.com/mateuszkardas/toon-go/releases/tag/v0.1.0
