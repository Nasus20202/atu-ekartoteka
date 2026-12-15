# Spec Delta

## MODIFIED Requirements

### Requirement: Crawler Rules Keep Out Private Sections

`robots.txt` SHALL allow every path, except `/api/` and the guarded sections of the page routes. A guarded section is the first path segment of a route in `routes.json` whose guard is not `public`, such as `/dashboard` and `/admin`. The server SHALL derive these sections from `routes.json` when it starts, so a new guarded section is denied without a separate edit. `robots.txt` SHALL be served without reading the request.

#### Scenario: Crawler reads robots.txt

- **WHEN** a crawler requests `/robots.txt`
- **THEN** it may crawl `/` and is denied `/api/`, `/dashboard` and `/admin`

#### Scenario: New guarded section

- **GIVEN** a route under `/reports` whose guard is `admin` in `routes.json`
- **WHEN** the server starts
- **THEN** `robots.txt` denies `/reports`
