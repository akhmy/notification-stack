CREATE TABLE event_routes (
    event_type    TEXT NOT NULL,
    channel_id    INT  REFERENCES channels(id),
    template_file TEXT NOT NULL,
    priority      INT  NOT NULL CHECK (priority > 0),

    PRIMARY KEY (event_type, channel_id),
    UNIQUE (event_type, priority) DEFERRABLE INITIALLY DEFERRED
);