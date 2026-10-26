DELETE FROM event_routes
WHERE (event_type, channel_id) IN
      (
       ('user_signup', 1),
       ('user_signup', 2),
       ('user_signup', 3)
      );