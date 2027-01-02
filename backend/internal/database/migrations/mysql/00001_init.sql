-- +goose Up
CREATE TABLE users (
    id               BIGINT       NOT NULL PRIMARY KEY,
    username         VARCHAR(32)  NOT NULL,
    display_name     VARCHAR(64) NOT NULL,
    password_hash    VARCHAR(255) NOT NULL,
    bio              VARCHAR(128) NOT NULL DEFAULT '',
    approval_message VARCHAR(255) NULL,
    approved_at      BIGINT       NULL,
    approved_by_id   BIGINT       NULL,
    is_admin         BOOLEAN      NOT NULL DEFAULT FALSE,
    deleted_at       BIGINT       NULL,
    created_at       BIGINT       NOT NULL,
    updated_at       BIGINT       NOT NULL,

    UNIQUE (username),
    FOREIGN KEY (approved_by_id) REFERENCES users(id) ON DELETE SET NULL
);

CREATE TABLE sessions (
    id          BIGINT        NOT NULL PRIMARY KEY,
    user_id     BIGINT        NOT NULL,
    token_hash  VARCHAR(128)  NOT NULL,
    user_agent  VARCHAR(512)  NOT NULL,
    ip_address  VARBINARY(16) NOT NULL,
    exp_at      BIGINT        NOT NULL,
    hard_exp_at BIGINT        NOT NULL,
    created_at  BIGINT        NOT NULL,

    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE TABLE events (
    id                BIGINT       NOT NULL PRIMARY KEY,
    owner_id          BIGINT       NOT NULL,
    slug              VARCHAR(128) NOT NULL,
    name              VARCHAR(128) NOT NULL,
    overview          JSON         NULL,
    playlist_url      VARCHAR(128) NULL,
    is_draft          BOOLEAN      NOT NULL,
    allows_uploads    BOOLEAN      NOT NULL,
    starts_at         BIGINT       NOT NULL,
    max_storage_bytes BIGINT       NOT NULL,
    created_at        BIGINT       NOT NULL,
    updated_at        BIGINT       NOT NULL,

    UNIQUE (owner_id, slug),
    FOREIGN KEY (owner_id) REFERENCES users(id) ON DELETE RESTRICT
);

CREATE TABLE event_members (
    id          INT         NOT NULL AUTO_INCREMENT PRIMARY KEY,
    event_id    BIGINT      NOT NULL,
    user_id     BIGINT      NOT NULL,
    role        VARCHAR(16) NOT NULL,
    rsvp_status VARCHAR(32) NOT NULL,
    added_at    BIGINT      NOT NULL,

    UNIQUE (event_id, user_id),
    FOREIGN KEY (event_id) REFERENCES events(id) ON DELETE CASCADE,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE TABLE event_locations (
    id           INT          NOT NULL AUTO_INCREMENT PRIMARY KEY,
    event_id     BIGINT       NOT NULL,
    is_sensitive BOOLEAN      NOT NULL,
    name         VARCHAR(128) NOT NULL,

    city         VARCHAR(128) NOT NULL,
    state        VARCHAR(64)  NOT NULL,
    street       VARCHAR(128) NOT NULL,
    neighborhood VARCHAR(128) NOT NULL,
    number       VARCHAR(16)  NOT NULL,
    zip_code     VARCHAR(16)  NOT NULL,

    latitude  DECIMAL(9, 6) NULL,
    longitude DECIMAL(9, 6) NULL,
    place_id  VARCHAR(255)  NULL,
    maps_cid  VARCHAR(32)   NULL,

    UNIQUE (event_id),
    FOREIGN KEY (event_id) REFERENCES events(id) ON DELETE CASCADE
);

CREATE TABLE attachments (
    id            BIGINT       NOT NULL PRIMARY KEY,
    uploaded_by   BIGINT       NULL,
    name          VARCHAR(255) NOT NULL,
    storage_key   VARCHAR(512) NOT NULL,
    content_type  VARCHAR(128) NOT NULL,
    size_bytes    BIGINT       NOT NULL,
    exif_status   VARCHAR(16)  NOT NULL,
    camera_make   VARCHAR(128) NOT NULL DEFAULT '',
    camera_model  VARCHAR(128) NOT NULL DEFAULT '',
    lens_model    VARCHAR(255) NOT NULL DEFAULT '',
    focal_length  DOUBLE       NOT NULL DEFAULT 0,
    aperture      DOUBLE       NOT NULL DEFAULT 0,
    shutter_speed VARCHAR(32)  NOT NULL DEFAULT '',
    iso           INT          NOT NULL DEFAULT 0,
    taken_at      BIGINT       NOT NULL DEFAULT 0,
    created_at    BIGINT       NOT NULL,

    UNIQUE (storage_key),
    FOREIGN KEY (uploaded_by) REFERENCES users(id) ON DELETE SET NULL
);

CREATE INDEX idx_attachments_exif_status_id
    ON attachments (exif_status, id);

CREATE TABLE event_attachments (
    event_id      BIGINT NOT NULL,
    attachment_id BIGINT NOT NULL,
    created_at    BIGINT NOT NULL,

    PRIMARY KEY (event_id, attachment_id),
    FOREIGN KEY (event_id) REFERENCES events(id) ON DELETE CASCADE,
    FOREIGN KEY (attachment_id) REFERENCES attachments(id) ON DELETE CASCADE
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
    ram_gb             FLOAT        NOT NULL,
    gpu_vendor         VARCHAR(128) NOT NULL,
    gpu_renderer       VARCHAR(255) NOT NULL,
    screen_width       INT          NOT NULL,
    screen_height      INT          NOT NULL,
    device_pixel_ratio FLOAT        NOT NULL,
    max_touch_points   SMALLINT     NOT NULL,
    is_mobile          BOOLEAN      NOT NULL,
    is_webdriver       BOOLEAN      NOT NULL,

    net_effective_type VARCHAR(16)  NOT NULL,
    net_rttms          INT          NOT NULL,
    net_downlink_mbps  FLOAT        NOT NULL,
    save_data          BOOLEAN      NOT NULL,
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
DROP TABLE event_attachments;
DROP TABLE attachments;
DROP TABLE event_locations;
DROP TABLE event_members;
DROP TABLE sessions;
DROP TABLE events;
DROP TABLE users;
