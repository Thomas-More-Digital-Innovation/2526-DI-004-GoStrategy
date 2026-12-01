# Changelog

All notable changes to this project will be documented in this file.

## [0.8.0] - 01-12-2026

### Added
- **Friendships**: Added a friends system with friend codes and a friends list. (#250)
- **Friend Profiles & Leaderboards**: Added profile pages for friends and friends-only leaderboards. (#275)
- **Login Redirect**: Login now redirects back to the page the user came from via a `next` parameter. (#248)
- **Fuzz Testing**: Added fuzz tests for game sessions, game invariants, and AI & board move generation. (#264, #268, #269)
- **Smooth Background Transition**: Background image now cross-fades when switching. (#277)
- **Sliding Tab Animation**: Tabs now animate with a sliding indicator. (#278)

### Changed
- **Case-Insensitive Usernames**: Username registration now enforces lowercase checks to prevent duplicate names differing only by case. (#247)
- **Button Click Behaviour**: Restyled button click feedback. (#279)
- **Meet Our AI Page**: Removed the page title. (#276)
- **CI**: Bumped golangci-lint to v2.15.0. (#251)
- **Dependency Updates**: Bumped `gorilla/websocket` to main, plus Svelte, tooling and GitHub Actions groups, `marked` (18.3.0), `cross-spawn` (7.1.2), `typescript-eslint` (8.74.0) and `@lucide/svelte` (1.79.0). (#245, #246, #253, #254, #256, #261, #262, #263, #270, #271, #272, #273, #274)

### Fixed
- **golangci-lint Revive Rules**: Revive config now specifies all previously assigned rules. (#249)
- **E2E Rate Limiting**: Fixed the e2e integration test tripping the rate limiter. (#255)
- **Stale Swagger Docs**: Regenerated outdated Swagger documentation. (#257)

## [0.7.3] - 19-11-2026

### Added
**Sonarjs**: Added sonarjs plugin to eslint. (#236)

### Changed
**Strengthen rules in golangci-lint**: added gocognit & nestif. (#237)

### Fixed
**Tidied up code complexity**: enforced by rules in sonarjs & gocognit/nestif (#236, #237)

## [0.7.2] - 19-11-2026

### Changed
- **Dependency & Base Image Updates**: Bumped Node from 26.12-alpine to 26.13-alpine and Prettier from 3.9.10 to 3.10.0. (#232, #233)

### Fixed
- **Security Vulnerability in Upstream nginx-unprivileged**: Resolved a CRITICAL CVE present in the upstream `nginx-unprivileged:1.31-alpine` image by running `apk upgrade` in the runtime build stage, ensuring Alpine security patches are applied regardless of upstream rebuild cadence. (#234)

### CI
- **Container Image Scanning**: Added a daily `image-audit` job to the Security Audit workflow that builds and scans both backend and frontend images with Trivy, reporting CRITICAL/HIGH findings via tracking issues and PR comments. (#235)

## [0.7.1] - 18-11-2026

### Added
- **Frontend Unit & E2E Integration Tests**: Added Vitest unit tests and Playwright E2E integration tests for the frontend. (#219)

### Changed
- **Generated Frontend Types from Backend**: Refactored frontend to generate TypeScript types directly from the backend, eliminating manual type duplication. (#224)
- **CI Overhaul**: Replaced Codecov with native coverage tools, migrated setup steps to composite dotactions, replaced the custom Playwright cache with the official Playwright container, and added caching to the E2E workflow. (#226, #227, #228, #230, #231)
- **Dependency Updates**: Bumped Svelte ecosystem, Vite (8.3.5), and `golang.org/x/crypto`.

### Fixed
- **Staging Trivy Vulnerability**: Fixed failing staging deployment caused by a Trivy vulnerability scan. (#196)
- **Removed Cookie PNPM Override**: Cleaned up lingering `pnpm` package override for `cookie`. (#225)

## [0.7.0] - 28-10-2026

### Added
- **Match History & Replay System**: Introduced match history tracking on user profiles with paged review of completed matches, match outcomes, and direct launch into the Game Theater for full replay review.
- **Client-Side Replay File Upload**: Added the ability to upload and validate local game replay JSON files directly in the browser for inspection in the Game Theater without sending data to the server, with session storage resilience across page reloads.
- **Move Retention & Lifecycle Pruning**: Implemented scheduled background pruning of detailed turn moves (`game_moves`) to manage database storage (retaining user matches for 30 days and AI vs AI / anonymous matches for 24 hours) while preserving game metadata records indefinitely.

### Changed
- **Dependency & Base Image Updates**: Upgraded Nginx unprivileged base image to 1.31-alpine, `@lucide/svelte` to 1.60.0, and `typescript-eslint` to 8.72.0.

### Fixed
- **Replay Metadata Preservation**: Fixed missing match context in exported replay files by bundling player usernames, game mode, win cause, and creation timestamp into the downloaded JSON and properly restoring them in the Game Theater.

## [0.6.0] - 26-10-2026

### Changed
- **SvelteKit 3 Upgrade**: Upgraded `@sveltejs/kit` to 3.0.0 alongside core Svelte ecosystem dependency updates.
- **Structured Logging (`slog`)**: Migrated standard library `log` calls across the backend to Go's structured `log/slog` logging framework.
- **Dependency & Base Image Updates**: Upgraded Node Docker base image to 26.11-alpine and Nginx unprivileged image to 1.30-alpine, and bumped tooling versions including ESLint (10.13.0), Vitest (5.0.5), and Playwright (1.64.1).
- **Security Workflow Optimization**: Improved CI security analysis workflow rollout.

### Fixed
- **Corepack Availability**: Resolved Corepack unavailability on Node 26 base container images.

## [0.5.1] - 22-10-2026

### Added
- **Dependabot Configuration**: Added automated dependency update configuration for Docker, Go backend, and frontend dependencies.
- **Security Workflow**: Integrated automated security analysis workflow into CI pipeline.

### Changed
- **Remove Bun Runtime**: Refactored frontend workflow to completely remove Bun from the codebase in favor of PNPM.
- **Dependency Updates**: Bumped Vite to 8.3.4, Node to 22.23.4, along with dependency group updates across Docker, Go, Svelte, and tooling ecosystems.

### Fixed
- **Nginx Non-Root User**: Fixed missing non-root user execution issue on the Nginx Alpine container image.

## [0.5.0] - 14-10-2026

### Added
- **Documentation System**: Added single-source documentation system with interactive reader route (`/docs`), automated GitHub Wiki synchronization, and deployment guides.
- **Open Source Page**: Introduced dedicated `/opensource` page highlighting license, self-hosting pillars, and system architecture.
- **Build Metadata in Sidebar**: Display current commit SHA and release version tag in the navigation sidebar.
- **Staging Deployment Pipeline**: Added automated CD workflow deploying the application stack to the staging VM environment.
- **CI Test Suite Integration**: Integrated Playwright E2E and Vitest unit testing suites directly into the frontend CI workflow.

### Changed
- **Card Component Unification**: Centralized visual presentation across screens using the shared `Card` primitive.
- **Composite Setup Actions**: Refactored frontend and backend CI setup into modular composite GitHub Actions.
- **Nightly CodeQL Scanning**: Configured advanced security scanning to run nightly across the codebase.
- **Lefthook Modernization**: Migrated Git pre-commit hooks to the modern jobs pattern and integrated Gitleaks secret scanning.

### Fixed
- **CI Caching in Security Workflow**: Resolved pnpm cache validation failures when dependencies are not installed.
- **Docker Shell Execution**: Fixed deployment scripts defaulting to fish shell instead of bash.
- **Pipeline Permissions**: Resolved pipeline failures caused by file permission mismatches on `.env`.

## [0.4.1] - 12-10-2026

### Added
- **Two Square Rule**: Added game logic enforcing the two square rule common in stratego games.

### Changed
- **Improve MCTS Speed**: Improved the MCTS Speed by removing slow patterns.

### Security
- **Vulnerability Audits**: Resolved automated audit security vulnerabilities across backend dependencies.

## [0.4.0] - 07-10-2026

### Added
- **AI Opponents**: Introduced Heuristic, Minimax, and Monte Carlo Tree Search (MCTS) engine implementations available for games and simulation benchmarking.
- **Board Setup Export**: Added export functionality for custom board setups to JSON and binary formats for analysis and external training.
- **Connection Status**: Added real-time WebSocket connection state indicator to the profile card in the sidebar.
- **Game Matchup Display**: Added matchup overview to the game info card displaying opponent and AI details.
- **Testing & Quality Tooling**: Integrated ESLint, Prettier, Vitest, and Playwright alongside Lefthook pre-commit hooks for comprehensive code quality and test automation.

### Changed
- **Frontend Architecture**: Overhauled frontend architecture into a feature-first structure, colocating route-specific components, state machines, and controllers within `routes/game/[id]`.
- **Game Identifiers**: Migrated custom game identifiers to standardized ULID generation across backend models and routes.
- **Iconography**: Replaced raw emoji icons across the user interface with Lucide SVG icons.
- **Visual Refinements**: Centered and refined the game board layout, incorporated the GoStrategy logo into the game view, and removed question mark placeholders on empty tiles.
- **CI/CD Workflows**: Corrected workflow permissions in CD and CodeQL pipelines and removed auto-commits from the backend CI pipeline.
- **Dependency Management**: Synchronized Bun and PNPM lockfiles, bumped pipeline tool versions, and updated core package dependencies.

### Fixed
- **Setup Mode Exit**: Fixed issue where navigating back to the menu during the board setup phase failed to terminate the active game session.
- **Board Alignment**: Resolved CSS layout issue causing the game board to render off-center on wide viewports.
- **Setup Validation**: Enforced backend piece count and board boundary validations on custom board setup submissions.

### Security
- **Vulnerability Audits**: Resolved automated audit security vulnerabilities across backend and frontend dependencies.

## [0.3.2] - 03-06-2026

### Added
- **Game Duration Tracking**: Recorded explicit `started_at` and `ended_at` timestamps for game sessions to track match durations.

### Changed
- **Codebase Architecture & DRY**: Consolidated packages into `internal/`, eliminated duplicate logic, and standardized unit tests using `stretchr/testify/assert`.
- **API Documentation**: Aligned OpenAPI/Swagger specifications with restructured API routes and schema contracts.
- **CI & Formatting**: Hardened backend CI workflows and integrated automated formatting checks.

### Fixed
- **AI Match Stats**: Fixed stat resolution to ensure AI vs AI matches do not inadvertently award player win/loss records.
- **Log-Identified Edge Cases**: Resolved runtime edge cases and error handling regressions uncovered during log analysis.

## [0.3.1] - 28-05-2026

### Added
- **Accessibility (a11y)**: Integrated comprehensive keyboard navigation and ARIA labeling on the game board.
- **Rate Limiting**: Added secondary user-level rate limits for sensitive actions (creation, password changes).
- **AI vs AI Auto-Pause**: Implemented automatic pausing of AI vs AI games when no observers are connected.
- **UX Feedback**: Added "Reconnecting..." status indicators for socket drops.
- **Reconnect Button**: Added a button on the home page to allow users to reconnect to active games waiting for cleanup.

### Changed
- **Authentication**: Redesigned and improved the login and registration screens for a premium feel.
- **Refactoring**: Refactored the backend code, specifically targeting the API package.
- **Security**: Hardened username input validation using stricter regex sanitization to prevent injection.
- **Reliability**: Configured exponential backoff for WebSocket reconnections with reactive UI states.
- **AI vs AI Lifecycle**: Added a 30-second wait interval for grace-period cleanup of AI vs AI games.
- **Testing**: Increased test coverage to >60% across API packages and WebSocket connections.

### Fixed
- **Game Limiting**: Fixed issue allowing multiple active games per user, restricting to one active game at a time.

## [0.3.0] - 07-05-2026

### Added
- **Data Integrity**: Implement `deleted_at` patterns (soft deletes) for users and game sessions.

### Changed
- **Database**: Remove schema.sql and create a migration system (gorm or similar).
- **Rebranding**: Rebranding to GoStrategy for legal reasons #StayOpenSource.

## [0.2.2] - 04-05-2026

### Added
- Message on screens smaller than 1200px telling users to switch to a larger screen.
- Add gosec & npm audit to github actions.

### Changed
- Changed the AI vs AI board setup interface to clearly indicate which AI you are setting up.
- Add highlighting around the board to indicate whose turn it is.

### Fixed
- Fixed broken CHANGELOG.md symlink.
- Color of setup board is opposite of what it should be during setup phase.

## [0.2.1] - 03-05-2026

### Added
- Ability to see the username or AI name in the game info.
- Ability to change the password of the currently logged in user.

### Changed
- Show full early access disclaimer on the home screen.
- Centralized toast messages for better UX.
- Remove alert at end of game.

### Fixed
- `Profile` & `Board Setup` pages showing login screen after reloading the page.
- Server status indicator in the sidebar not working.
- Name tag at bottom of sidebar not routing to profile page.
- CodeQL scanning paths optimized to reduce unnecessary CI compute.

## [0.2.0] - 02-05-2026

### Added
- **Database Migrations:** Implemented a robust SQL migration system using Go's `embed` filesystem.
- **Session Persistence:** Games and moves are now automatically saved to the database.
- **User Stats:** Automated tracking of wins, losses, and move counts for registered users.
- **Setup Phase Timeout:** Added a 5-minute automated setup phase with warnings to prevent stalled games.
- **JWT v5 Migration:** Upgraded security infrastructure to use the latest `golang-jwt/v5` standard.
- **IP Rate Limiting:** Added protection against brute-force attacks on authentication endpoints.

### Changed
- **Concurrency Overhaul:** Optimized `GameRunner` and `WSHub` with event-driven channels, eliminating busy-waiting and reducing mutex contention.
- **Standardized Logging:** Refactored logging to use a consistent `[Time] [Tag] [Location] [User] Message` format.
- **AI Turn Pacing:** Improved AI move synchronization to ensure smooth animations in the frontend.

### Fixed
- Illegal piece movement validation (e.g., Flags can no longer move).
- Game state broadcasting regressions during high-concurrency sessions.
- Authorization leaks where spectators could occasionally attempt to send moves.

## [0.1.1] - 13-04-2026

### Fixed
- Mutex contention issues identified in system audit.
- Empty CORS origin handling.
- API path parameter inconsistencies.

## [0.1.0] - 03-04-2026

### Added
- Initial functional release of GoStrategy with Human-vs-AI and AI-vs-AI modes.
- Basic WebSocket implementation for game updates.
- In-memory session management.
