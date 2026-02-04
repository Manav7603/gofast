# Changelog

## [2.0.0] - 2025-12-31

### 🎉 Major Release - TypeScript Support & Framework Expansion

### Added
- **TypeScript Support**: Full TypeScript support for React Vite and Express
- **Language Selection**: Choose JavaScript or TypeScript at project creation
- **New Frontend Frameworks**:
  - Next.js (JavaScript & TypeScript) - Basic implementation
  - Angular (TypeScript only) - Placeholder structure
- **New Backend Frameworks**:
  - Fastify (JavaScript & TypeScript) - Basic implementation
  - NestJS (TypeScript only) - Placeholder structure
- **New Authentication Providers**:
  - GitHub OAuth - Basic implementation
  - Email + Password with bcrypt - Basic implementation
- **New Databases**:
  - MySQL with Docker - Basic implementation
  - MongoDB with Docker - Basic implementation
- **Dynamic Template Resolution**: Automatic path resolution based on language choice
- **Automatic Language Switching**: TS-only frameworks (Angular, NestJS) auto-switch to TypeScript

### Changed
- **Template Structure**: Reorganized from `frontend/react-vite-js` to `frontend/react-vite/js`
- **CLI Flow**: Added language selection as step 2
- **Prompts Order**: Authentication now asked before backend (more logical flow)
- **Generator Logic**: Enhanced to support dynamic language-based template paths
- **Placeholder System**: Extended with `__LANGUAGE__`, `__FRONTEND__`, `__BACKEND__`, etc.

### Maintained
- **100% Backward Compatibility**: All v1 scenarios work identically
- **Zero Breaking Changes**: Existing v1 users unaffected
- **Feature-Based Architecture**: Composable template system preserved

### Technical Details
- Strict TypeScript configurations (tsconfig.json)
- Type-safe implementations (no `any` usage)
- Path aliases where applicable
- Proper TypeScript project structures (src/ directories for backend)

### Testing
- ✅ v1 backward compatibility test passed
- ✅ v2 TypeScript generation test passed
- ✅ Template structure verified
- ✅ No regressions detected

## [1.0.0] - 2024-12-29

### Initial Release
- Interactive CLI for project generation
- React with Vite (JavaScript)
- Node.js with Express
- Google OAuth (JWT & SSO)
- PostgreSQL with Docker
- Feature-based composable templates
- Automatic auth integration
- Migration management

