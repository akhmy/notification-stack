CREATE TABLE preferences (
    user_id    BIGINT NOT NULL,
    channel_id INT    REFERENCES channels(id),
    address    TEXT   NOT NULL,

    PRIMARY KEY (user_id, channel_id)
);
