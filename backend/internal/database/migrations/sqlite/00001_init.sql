-- +goose Up
CREATE TABLE users (
    id               BIGINT       NOT NULL PRIMARY KEY,
    username         VARCHAR(32)  NOT NULL,
    display_name     VARCHAR(128) NOT NULL,
    password_hash    VARCHAR(255) NOT NULL,
    bio              VARCHAR(128) NOT NULL DEFAULT '',
    approval_message VARCHAR(255) NULL,
    approved_at      BIGINT       NULL,
    approved_by_id   BIGINT       NULL,
    is_admin         INTEGER      NOT NULL DEFAULT 0,
    deleted_at       BIGINT       NULL,
    created_at       BIGINT       NOT NULL,
    updated_at       BIGINT       NOT NULL,

    UNIQUE (username),
    FOREIGN KEY (approved_by_id) REFERENCES users(id) ON DELETE SET NULL
);

CREATE TABLE sessions (
    id          BIGINT NOT NULL PRIMARY KEY,
    user_id     BIGINT NOT NULL,
    token_hash  VARCHAR(128) NOT NULL,
    user_agent  VARCHAR(512) NOT NULL,
    ip_address  BLOB NOT NULL,
    exp_at      BIGINT NOT NULL,
    hard_exp_at BIGINT NOT NULL,
    created_at  BIGINT NOT NULL,

    CHECK (length(ip_address) BETWEEN 1 AND 16),
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE TABLE events (
    id                BIGINT  NOT NULL PRIMARY KEY,
    owner_id          BIGINT  NOT NULL,
    slug              TEXT    NOT NULL,
    name              TEXT    NOT NULL,
    overview          TEXT    NULL,
    playlist_url      TEXT    NULL,
    is_draft          INTEGER NOT NULL,
    starts_at         BIGINT  NOT NULL,
    max_storage_bytes BIGINT  NOT NULL
    created_at        BIGINT  NOT NULL,
    updated_at        BIGINT  NOT NULL,

    UNIQUE (owner_id, slug),
    CHECK (overview IS NULL OR json_valid(overview)),
    FOREIGN KEY (owner_id) REFERENCES users(id) ON DELETE RESTRICT
);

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

CREATE TABLE event_locations (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    event_id     BIGINT       NOT NULL,
    is_sensitive INTEGER      NOT NULL,
    name         VARCHAR(128) NOT NULL,

    city         VARCHAR(128) NOT NULL,
    state        VARCHAR(64)  NOT NULL,
    street       VARCHAR(128) NOT NULL,
    neighborhood VARCHAR(128) NOT NULL,
    number       VARCHAR(16)  NOT NULL,
    zip_code     VARCHAR(16)  NOT NULL,

    latitude  REAL NULL,
    longitude REAL NULL,

    UNIQUE (event_id),
    FOREIGN KEY (event_id) REFERENCES events(id) ON DELETE CASCADE
);

CREATE TABLE client_telemetry (
    id      BIGINT      NOT NULL PRIMARY KEY,
    user_id BIGINT      NOT NULL,
    tab_id  VARCHAR(64) NOT NULL,

    app_version      VARCHAR(32)  NOT NULL,
    route            VARCHAR(255) NOT NULL,
    visibility_state VARCHAR(16)  NOT NULL,
    uptime_millis    BIGINT       NOT NULL,
    dom_nodes        INT          NOT NULL,
    component_count  INT          NOT NULL,
    js_error_count   INT          NOT NULL,

    used_heap_bytes    BIGINT      NOT NULL,
    total_heap_bytes   BIGINT      NOT NULL,
    long_task_count    INT         NOT NULL,
    long_task_total_ms INT         NOT NULL,
    cpu_pressure       VARCHAR(16) NOT NULL,

    platform           VARCHAR(32)  NOT NULL,
    platform_version   VARCHAR(32)  NOT NULL,
    arch               VARCHAR(16)  NOT NULL,
    cpu_cores          SMALLINT     NOT NULL,
    ram_gb             REAL         NOT NULL,
    gpu_vendor         VARCHAR(128) NOT NULL,
    gpu_renderer       VARCHAR(255) NOT NULL,
    screen_width       INT          NOT NULL,
    screen_height      INT          NOT NULL,
    device_pixel_ratio REAL         NOT NULL,
    max_touch_points   SMALLINT     NOT NULL,
    is_mobile          INTEGER      NOT NULL,
    is_webdriver       INTEGER      NOT NULL,

    net_effective_type VARCHAR(16)  NOT NULL,
    net_rttms          INT          NOT NULL,
    net_downlink_mbps  REAL         NOT NULL,
    save_data          INTEGER      NOT NULL,
    browser_lang       VARCHAR(32)  NOT NULL,
    timezone           VARCHAR(64)  NOT NULL,
    user_agent         VARCHAR(512) NOT NULL,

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
DROP TABLE event_locations;
DROP TABLE sessions;
DROP TABLE events;
DROP TABLE users;
