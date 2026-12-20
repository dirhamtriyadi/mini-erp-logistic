-- Changes are captured in the SAME transaction as the business write.
CREATE TABLE activity_logs (
 id BIGSERIAL PRIMARY KEY,
 kind TEXT NOT NULL CHECK(kind IN ('request_started','request_completed','data_change')),
 request_id TEXT NOT NULL DEFAULT '',
 actor_id BIGINT,
 actor_name TEXT NOT NULL DEFAULT '',
 attempted_subject TEXT NOT NULL DEFAULT '',
 db_user TEXT NOT NULL DEFAULT session_user,
 action TEXT NOT NULL,
 resource TEXT NOT NULL DEFAULT '',
 resource_id TEXT NOT NULL DEFAULT '',
 method TEXT NOT NULL DEFAULT '',
 route TEXT NOT NULL DEFAULT '',
 status INTEGER,
 ip_address TEXT NOT NULL DEFAULT '',
 user_agent TEXT NOT NULL DEFAULT '',
 duration_ms BIGINT,
 before_data JSONB,
 after_data JSONB,
 credential_changed BOOLEAN NOT NULL DEFAULT false,
 created_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp()
);
CREATE INDEX activity_logs_created ON activity_logs(created_at DESC,id DESC);
CREATE INDEX activity_logs_request ON activity_logs(request_id,id);
CREATE INDEX activity_logs_actor ON activity_logs(actor_id,created_at DESC);
CREATE INDEX activity_logs_resource ON activity_logs(resource,resource_id,id);
CREATE INDEX activity_logs_kind ON activity_logs(kind,created_at DESC);
CREATE FUNCTION reject_audit_mutation() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN RAISE EXCEPTION 'audit history is append-only'; END;
$$;
CREATE TRIGGER immutable_activity_rows BEFORE UPDATE OR DELETE ON activity_logs FOR EACH ROW EXECUTE FUNCTION reject_audit_mutation();
CREATE TRIGGER immutable_activity_truncate BEFORE TRUNCATE ON activity_logs FOR EACH STATEMENT EXECUTE FUNCTION reject_audit_mutation();
CREATE TRIGGER immutable_visit_audit BEFORE UPDATE OR DELETE ON audits FOR EACH ROW EXECUTE FUNCTION reject_audit_mutation();
CREATE TRIGGER immutable_visit_audit_truncate BEFORE TRUNCATE ON audits FOR EACH STATEMENT EXECUTE FUNCTION reject_audit_mutation();
CREATE TRIGGER immutable_load_revisions BEFORE UPDATE OR DELETE ON load_revisions FOR EACH ROW EXECUTE FUNCTION reject_audit_mutation();
CREATE TRIGGER immutable_load_revisions_truncate BEFORE TRUNCATE ON load_revisions FOR EACH STATEMENT EXECUTE FUNCTION reject_audit_mutation();
CREATE FUNCTION capture_activity_change() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE old_row JSONB; new_row JSONB; row_key TEXT; changed_credentials BOOLEAN;
BEGIN
 IF TG_OP <> 'INSERT' THEN old_row := to_jsonb(OLD); END IF;
 IF TG_OP <> 'DELETE' THEN new_row := to_jsonb(NEW); END IF;
 changed_credentials := (TG_TABLE_NAME='users' AND old_row->>'password_hash' IS DISTINCT FROM new_row->>'password_hash');
 -- Never store credentials, credential hashes or OTP codes in history.
 old_row := old_row - ARRAY['password_hash','code_hash','password','token','secret','otp','code'];
 new_row := new_row - ARRAY['password_hash','code_hash','password','token','secret','otp','code'];
 -- Business item codes are not credentials.
 IF TG_TABLE_NAME='items' THEN
  IF TG_OP <> 'INSERT' THEN old_row := old_row || jsonb_build_object('code',OLD.code); END IF;
  IF TG_OP <> 'DELETE' THEN new_row := new_row || jsonb_build_object('code',NEW.code); END IF;
 END IF;
 row_key := COALESCE(new_row->>'id',old_row->>'id',new_row->>'phone',old_row->>'phone',new_row->>'method',old_row->>'method',
   concat_ws(':',COALESCE(new_row->>'user_id',old_row->>'user_id'),COALESCE(new_row->>'role_id',old_row->>'role_id'),COALESCE(new_row->>'permission_id',old_row->>'permission_id')));
 INSERT INTO activity_logs(kind,request_id,actor_id,actor_name,action,resource,resource_id,before_data,after_data,credential_changed)
 VALUES('data_change',COALESCE(current_setting('aruslog.request_id',true),''),NULLIF(current_setting('aruslog.actor_id',true),'')::bigint,
 COALESCE(NULLIF(current_setting('aruslog.actor_name',true),''),'database:'||session_user),lower(TG_OP),TG_TABLE_NAME,row_key,old_row,new_row,COALESCE(changed_credentials,false));
 RETURN NULL;
END;
$$;
DO $$ DECLARE table_name TEXT;
BEGIN
 FOREACH table_name IN ARRAY ARRAY['users','roles','permissions','user_roles','user_permissions','role_permissions','auth_defaults','items','expeditions','vehicles','visits','loads','load_revisions','weighings','gate_outs','audits','otp_challenges'] LOOP
 IF table_name NOT IN ('audits','load_revisions') THEN
 EXECUTE format('CREATE TRIGGER prevent_unlogged_truncate BEFORE TRUNCATE ON %I FOR EACH STATEMENT EXECUTE FUNCTION reject_audit_mutation()',table_name);
 END IF;
 EXECUTE format('CREATE TRIGGER record_activity AFTER INSERT OR UPDATE OR DELETE ON %I FOR EACH ROW EXECUTE FUNCTION capture_activity_change()',table_name);
 END LOOP;
END $$;
