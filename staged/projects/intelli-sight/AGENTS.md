# Repository Guidelines

## General Rules
- Don't create documents (markdown etc.) after modifications.
- Don't program defensively.

## Project Structure & Module Organization
- `src/main/java`: Spring Boot code — `controller`, `service`, `repository`, `config`, `dto`, `entity`, `util`.
- `src/main/resources`: application config, templates/static assets.
- `src/test/java`: JUnit/Spring tests mirroring source packages.
- `docs/`: design notes (see `docs/SYSTEM_ARCHITECTURE.md`).
- `docker-compose*.yml`, `Dockerfile`, `nginx.conf.template`: containerization and gateway.
- `quick-deploy.sh`: production deployment (the app jar is built inside the Docker image, not on the host).
- `.env.template` → copy to `.env` for local/dev settings. Do not commit secrets.

## Build, Test, and Development Commands
- **JDK 17 required.** `.envrc` pins `JAVA_HOME` (needs `direnv allow` once). Without direnv, run `export JAVA_HOME=$(/usr/libexec/java_home -v 17)` first.
- `mvn clean package`: build fat JAR to `target/intelli-sight.jar`.
- `mvn test`: run unit/integration tests.
- `mvn spring-boot:run`: launch app locally.
- `docker-compose up -d`: start local stack (expects a populated `.env`).
- `./quick-deploy.sh`: production-oriented script.

## Coding Style & Naming Conventions
- Language: Java 17, UTF-8, 4-space indent.
- Classes: PascalCase; methods/fields: camelCase; constants: UPPER_SNAKE_CASE.
- Prefer constructor injection; use Lombok (`@RequiredArgsConstructor`, `@Slf4j`).
- Keep packages cohesive: API in `controller`, business logic in `service`, data in `repository`/`entity`, configuration in `config`.
- Validate inputs with `jakarta.validation` annotations and Spring validators.

## Testing Guidelines
- Frameworks: JUnit, Spring Boot Test, Spring Security Test.
- Test files end with `*Test.java`; mirror source packages.
- Use `@WebMvcTest`/`@DataJpaTest` for slices, `@SpringBootTest` for full context.
- Run with `mvn test` (or `mvn verify`); focus coverage on services, security, and controllers.

## Commit & Pull Request Guidelines
- Commits: concise, imperative subject; details in body when needed.
- PRs: clear description, linked issues, test notes, and screenshots for UI.
- Ensure tests pass locally (`mvn -q -DskipTests=false test`) and update `.env.template` if config changes.

## Security & Configuration
- Never commit secrets; derive `.env` from `.env.template`.
- Review `docs/SYSTEM_ARCHITECTURE.md` when touching auth, rate limiting, or logging.

## Architecture Principles
- Do not preserve backward compatibility. Remove obsolete paths instead of adding compatibility layers, fallbacks, or compatibility migrations. Database schema changes still go through Flyway (`src/main/resources/db/flyway/`).
- Choose the simplest implementation that fully meets the current requirements. Avoid speculative abstractions, configuration, and indirection.
- Grow the system in layers. Start from the smallest version that works end to end, and add each new capability on top of a product that already works. Never trade a working product for unfinished complexity.
- Keep components modular and concerns clearly separated.
- Prefer established, well-maintained libraries when they reduce overall complexity or improve reliability. Do not reimplement common functionality without a clear reason.
- Lean on the dependencies already in the project before writing your own implementation or adding packages. Do not assume a library lacks a capability without checking its documentation and types.
- Make architectural decisions for the long term. Do not accept a stopgap that only works for now.