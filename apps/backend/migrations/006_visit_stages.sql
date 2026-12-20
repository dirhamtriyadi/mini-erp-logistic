-- Expand the workflow without changing existing visit identities or queue numbers.
ALTER TABLE visits DROP CONSTRAINT visits_status_check;
ALTER TABLE visits ADD CONSTRAINT visits_status_check CHECK (status IN
 ('registered','queued','loading','loaded','weighed','waiting_exit','exited'));
INSERT INTO audits (visit_id,actor,action)
 SELECT id,'system:migration006','waiting_exit' FROM visits WHERE status='weighed';
UPDATE visits SET status='waiting_exit' WHERE status='weighed';
