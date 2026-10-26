INSERT INTO event_routes(event_type, channel_id, template_file, priority)
VALUES
    ('user_signup', 1, 'file_signup.gotmpl', 1),
    ('user_signup', 2, 'email_signup.gotmpl', 2),
    ('user_signup', 3, 'telegram_signup.gotmpl', 3);