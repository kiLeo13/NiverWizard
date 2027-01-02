-- +goose Up
CREATE TABLE users (
    id               BIGINT  NOT NULL PRIMARY KEY,
    username         TEXT    NOT NULL,
    display_name     TEXT    NOT NULL,
    password_hash    TEXT    NOT NULL,
    bio              TEXT    NOT NULL DEFAULT '',
    approval_message TEXT    NULL,
    approved_at      BIGINT  NULL,
    approved_by_id   BIGINT  NULL,
    is_admin         INTEGER NOT NULL DEFAULT 0,
    deleted_at       BIGINT  NULL,
    created_at       BIGINT  NOT NULL,
    updated_at       BIGINT  NOT NULL,

    UNIQUE (username),
    FOREIGN KEY (approved_by_id) REFERENCES users(id) ON DELETE SET NULL
);

CREATE TABLE sessions (
    id          BIGINT NOT NULL PRIMARY KEY,
    user_id     BIGINT NOT NULL,
    token_hash  TEXT   NOT NULL,
    user_agent  TEXT   NOT NULL,
    ip_address  BLOB   NOT NULL,
    exp_at      BIGINT NOT NULL,
    hard_exp_at BIGINT NOT NULL,
    created_at  BIGINT NOT NULL,

    CHECK (length(ip_address) BETWEEN 1 AND 16),
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE INDEX idx_sessions_user_id
    ON sessions (user_id);

CREATE TABLE events (
    id                BIGINT  NOT NULL PRIMARY KEY,
    owner_id          BIGINT  NOT NULL,
    slug              TEXT    NOT NULL,
    name              TEXT    NOT NULL,
    overview          TEXT    NULL,
    playlist_url      TEXT    NULL,
    is_draft          INTEGER NOT NULL,
    allows_uploads    INTEGER NOT NULL,
    starts_at         BIGINT  NOT NULL,
    max_storage_bytes BIGINT  NOT NULL,
    created_at        BIGINT  NOT NULL,
    updated_at        BIGINT  NOT NULL,

    UNIQUE (owner_id, slug),
    CHECK (overview IS NULL OR json_valid(overview)),
    FOREIGN KEY (owner_id) REFERENCES users(id) ON DELETE RESTRICT
);

CREATE INDEX idx_events_owner_id
    ON events (owner_id);

CREATE TABLE event_members (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    event_id    BIGINT NOT NULL,
    user_id     BIGINT NOT NULL,
    role        TEXT   NOT NULL,
    rsvp_status TEXT   NOT NULL,
    added_at    BIGINT NOT NULL,

    UNIQUE (event_id, user_id),
    FOREIGN KEY (event_id) REFERENCES events(id) ON DELETE CASCADE,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE INDEX idx_event_members_user_id
    ON event_members (user_id);

CREATE TABLE event_locations (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    event_id     BIGINT  NOT NULL,
    is_sensitive INTEGER NOT NULL,
    name         TEXT    NOT NULL,

    city         TEXT NOT NULL,
    state        TEXT NOT NULL,
    street       TEXT NOT NULL,
    neighborhood TEXT NOT NULL,
    number       TEXT NOT NULL,
    zip_code     TEXT NOT NULL,

    latitude  REAL NULL,
    longitude REAL NULL,
    place_id  TEXT NULL,
    maps_cid  TEXT NULL,

    UNIQUE (event_id),
    FOREIGN KEY (event_id) REFERENCES events(id) ON DELETE CASCADE
);

CREATE TABLE attachments (
    id            BIGINT PRIMARY KEY,
    uploaded_by   BIGINT NOT NULL,
    name          TEXT   NOT NULL,
    storage_key   TEXT   NOT NULL,
    content_type  TEXT   NOT NULL,
    size_bytes    BIGINT NOT NULL,
    exif_status   TEXT   NOT NULL,
    camera_make   TEXT   NOT NULL DEFAULT '',
    camera_model  TEXT   NOT NULL DEFAULT '',
    lens_model    TEXT   NOT NULL DEFAULT '',
    focal_length  REAL   NOT NULL DEFAULT 0,
    aperture      REAL   NOT NULL DEFAULT 0,
    shutter_speed TEXT   NOT NULL DEFAULT '',
    iso           INT    NOT NULL DEFAULT 0,
    taken_at      BIGINT NOT NULL DEFAULT 0,
    created_at    BIGINT NOT NULL,

    UNIQUE(storage_key),
    FOREIGN KEY (uploaded_by) REFERENCES users(id)
);

CREATE INDEX idx_attachments_exif_status
    ON attachments (exif_status);

CREATE TABLE event_attachments (
    event_id      BIGINT NOT NULL,
    attachment_id BIGINT NOT NULL,
    created_at    BIGINT NOT NULL,

    PRIMARY KEY (event_id, attachment_id),
    FOREIGN KEY (event_id) REFERENCES events(id) ON DELETE CASCADE,
    FOREIGN KEY (attachment_id) REFERENCES attachments(id) ON DELETE CASCADE
);

CREATE TABLE client_telemetry (
    id      BIGINT NOT NULL PRIMARY KEY,
    user_id BIGINT NOT NULL,
    tab_id  TEXT   NOT NULL,

    app_version      TEXT   NOT NULL,
    route            TEXT   NOT NULL,
    visibility_state TEXT   NOT NULL,
    uptime_millis    BIGINT NOT NULL,
    dom_nodes        INT    NOT NULL,
    component_count  INT    NOT NULL,
    js_error_count   INT    NOT NULL,

    used_heap_bytes    BIGINT NOT NULL,
    total_heap_bytes   BIGINT NOT NULL,
    long_task_count    INT    NOT NULL,
    long_task_total_ms INT    NOT NULL,
    cpu_pressure       TEXT   NOT NULL,

    platform           TEXT     NOT NULL,
    platform_version   TEXT     NOT NULL,
    arch               TEXT     NOT NULL,
    cpu_cores          SMALLINT NOT NULL,
    ram_gb             REAL     NOT NULL,
    gpu_vendor         TEXT     NOT NULL,
    gpu_renderer       TEXT     NOT NULL,
    screen_width       INT      NOT NULL,
    screen_height      INT      NOT NULL,
    device_pixel_ratio REAL     NOT NULL,
    max_touch_points   SMALLINT NOT NULL,
    is_mobile          INTEGER  NOT NULL,
    is_webdriver       INTEGER  NOT NULL,

    net_effective_type TEXT    NOT NULL,
    net_rttms          INT     NOT NULL,
    net_downlink_mbps  REAL    NOT NULL,
    save_data          INTEGER NOT NULL,
    browser_lang       TEXT    NOT NULL,
    timezone           TEXT    NOT NULL,
    user_agent         TEXT    NOT NULL,

    created_at BIGINT NOT NULL,

    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE INDEX idx_client_telemetry_user
    ON client_telemetry (user_id);

CREATE INDEX idx_client_telemetry_tab
    ON client_telemetry (tab_id);

CREATE INDEX idx_client_telemetry_created
    ON client_telemetry (created_at);

-- +goose Down
DROP TABLE client_telemetry;
DROP TABLE event_attachments;
DROP TABLE attachments;
DROP TABLE event_locations;
DROP TABLE event_members;
DROP TABLE sessions;
DROP TABLE events;
DROP TABLE users;
