-- Performance indexes and audit-log write policy (safe to run on existing databases).

-- Cap table joins and history pagination
CREATE INDEX IF NOT EXISTS idx_share_transactions_to_holder
  ON share_transactions (org_id, to_shareholder_id, share_class_id)
  WHERE to_shareholder_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_share_transactions_from_holder
  ON share_transactions (org_id, from_shareholder_id, share_class_id)
  WHERE from_shareholder_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_share_transactions_org_created
  ON share_transactions (org_id, created_at DESC);

-- Timelines and listings
CREATE INDEX IF NOT EXISTS idx_audit_log_org_created
  ON audit_log (org_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_documents_org_created
  ON documents (org_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_resolutions_org_created
  ON resolutions (org_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_esop_grants_org_grant_date
  ON esop_grants (org_id, grant_date DESC);

CREATE INDEX IF NOT EXISTS idx_compliance_items_org_status_due
  ON compliance_items (org_id, status, due_date);

CREATE INDEX IF NOT EXISTS idx_onboarding_cases_org
  ON onboarding_cases (org_id);

CREATE INDEX IF NOT EXISTS idx_onboarding_cases_stage_updated
  ON onboarding_cases (stage, updated_at DESC);

CREATE INDEX IF NOT EXISTS idx_directors_org_active
  ON directors (org_id, appointment_date)
  WHERE resignation_date IS NULL;

-- Audit log: append-only inserts (reads stay tenant-scoped via SELECT policy).
DO $$
BEGIN
  CREATE POLICY audit_log_insert ON audit_log
    FOR INSERT
    WITH CHECK (true);
EXCEPTION
  WHEN duplicate_object THEN NULL;
END
$$;

ANALYZE;