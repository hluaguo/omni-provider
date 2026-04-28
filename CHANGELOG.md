# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.1.0] - 2024-04-16

### Added

- Initial release of Omni-Provider
- Support for OpenAI provider (GPT-4, GPT-4o, GPT-4o-mini)
- Support for Anthropic provider (Claude 3 family)
- Support for Google Gemini provider (Gemini 1.5 series)
- Unified message format across all providers
- Streaming support via Go channels
- Type-safe native client access (AsOpenAI, AsAnthropic, AsGoogle)
- Unified error types with provider-specific mapping
- Factory pattern for dynamic provider creation
- SimpleCreate functions for quick provider instantiation
- Complete test suite
- Usage examples for basic, streaming, and multi-provider scenarios

[0.1.0]: https://github.com/hluaguo/omni-provider/releases/tag/v0.1.0
