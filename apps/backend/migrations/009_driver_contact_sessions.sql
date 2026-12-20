-- Phone-only entry is a guest session, never authentication of an existing user.
CREATE TABLE driver_sessions (
 id UUID PRIMARY KEY,
 phone TEXT NOT NULL,
 expires_at TIMESTAMPTZ NOT NULL,
 revoked_at TIMESTAMPTZ,
 created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX driver_sessions_expires ON driver_sessions(expires_at);
ALTER TABLE visits ADD COLUMN driver_session_id UUID REFERENCES driver_sessions(id);
CREATE INDEX visits_driver_session ON visits(driver_session_id,created_at DESC);
INSERT INTO auth_defaults(method,role_id)
 SELECT 'driver_contact',role_id FROM auth_defaults WHERE method='otp'
 ON CONFLICT(method) DO NOTHING;
CREATE TRIGGER prevent_unlogged_truncate BEFORE TRUNCATE ON driver_sessions FOR EACH STATEMENT EXECUTE FUNCTION reject_audit_mutation();
CREATE TRIGGER record_activity AFTER INSERT OR UPDATE OR DELETE ON driver_sessions FOR EACH ROW EXECUTE FUNCTION capture_activity_change();
