ALTER TABLE gate_outs ADD COLUMN user_name TEXT NOT NULL DEFAULT '';
UPDATE gate_outs SET user_name = users.name FROM users WHERE users.id = gate_outs.user_id;
