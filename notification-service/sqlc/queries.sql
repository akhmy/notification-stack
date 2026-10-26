-- name: ListUserEventRoutes :many
SELECT c.name, er.template_file, p.address
FROM event_routes er
JOIN preferences p ON p.channel_id = er.channel_id
JOIN channels c ON c.id = p.channel_id
WHERE er.event_type = sqlc.arg(event_type) AND
    p.user_id = sqlc.arg(user_id)
ORDER BY er.priority;
