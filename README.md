# Trakt

Minimal, API-first GPS tracking server.

Trakt collects GPS positions and exposes them through a REST API. Designed to be self-hosted without a built-in web interface.

**Current state:** Very early – design and planning phase.

## Architecture

Trakt focuses on GPS data collection. Other functionality is intended to be handled by external applications integrating via the API.

Access is controlled via API keys.

## Planned

- Support for multiple GPS protocols
- REST API for devices, positions, geofences and groups
- Event handling based on positions and geofence activity
- WebSocket for real-time updates (latest positions, events, etc.)
- API key management via CLI (create, list, revoke, delete)
  - Keys can be named and set to expire or never expire
  - Full key is only shown once at creation
  - Keys cannot be modified after creation
  - Role-based access (readonly / admin)
