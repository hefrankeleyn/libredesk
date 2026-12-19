LOCK TABLE users IN SHARE ROW EXCLUSIVE MODE;

ALTER TABLE conversations ADD COLUMN IF NOT EXISTS last_away_reply_round timestamptz;

CREATE TABLE IF NOT EXISTS agent_away_round (
    singleton boolean PRIMARY KEY DEFAULT true CHECK (singleton),
    agents_away bigint NOT NULL CHECK (agents_away >= 0),
    agents_available bigint NOT NULL CHECK (agents_available >= 0),
    started_at timestamptz
);

WITH counts AS (
    SELECT count(*) FILTER (WHERE availability_status IN ('away_manual', 'away_and_reassigning')) AS away,
           count(*) FILTER (WHERE availability_status NOT IN ('away_manual', 'away_and_reassigning')) AS available
    FROM users WHERE type = 'agent' AND enabled AND deleted_at IS NULL
)
INSERT INTO agent_away_round (agents_away, agents_available, started_at)
SELECT away, available,
    CASE WHEN away > 0 AND available = 0 THEN COALESCE(
        (SELECT max(created_at) FROM activity_logs WHERE activity_type = 'agent_online'),
        '1970-01-01'::timestamptz
    ) END
FROM counts
ON CONFLICT (singleton) DO NOTHING;

CREATE OR REPLACE FUNCTION track_agent_away_round() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
    before_state int := 0;
    after_state int := 0;
    away_delta int;
    available_delta int;
BEGIN
    IF TG_OP <> 'INSERT' AND OLD.type = 'agent' AND OLD.enabled AND OLD.deleted_at IS NULL THEN
        before_state := CASE WHEN OLD.availability_status IN ('away_manual', 'away_and_reassigning') THEN 1 ELSE 2 END;
    END IF;
    IF TG_OP <> 'DELETE' AND NEW.type = 'agent' AND NEW.enabled AND NEW.deleted_at IS NULL THEN
        after_state := CASE WHEN NEW.availability_status IN ('away_manual', 'away_and_reassigning') THEN 1 ELSE 2 END;
    END IF;
    IF before_state = after_state THEN
        RETURN NULL;
    END IF;

    away_delta := (after_state = 1)::int - (before_state = 1)::int;
    available_delta := (after_state = 2)::int - (before_state = 2)::int;

    -- The singleton update serializes concurrent changes across different agents.
    UPDATE agent_away_round SET
        started_at = CASE WHEN agents_away + away_delta > 0 AND agents_available + available_delta = 0
                          THEN COALESCE(started_at, clock_timestamp()) END,
        agents_away = agents_away + away_delta,
        agents_available = agents_available + available_delta
    WHERE singleton;
    RETURN NULL;
END;
$$;

DROP TRIGGER IF EXISTS track_agent_away_round ON users;
CREATE TRIGGER track_agent_away_round
AFTER INSERT OR UPDATE OF type, enabled, deleted_at, availability_status OR DELETE ON users
FOR EACH ROW EXECUTE FUNCTION track_agent_away_round();
