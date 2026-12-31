-- MasterCap Foundation Migration
-- Multi-tenant equity management platform for Tanzania

-- Enable extensions
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- Multi-tenancy foundation
CREATE TABLE organizations (
  id            UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  name          TEXT NOT NULL,
  brela_number  TEXT UNIQUE,
  tin_number    TEXT,                        -- encrypted at app layer
  incorporation_date DATE,
  share_capital NUMERIC(20,2),
  currency      TEXT DEFAULT 'TZS',
  status        TEXT DEFAULT 'active',
  plan          TEXT DEFAULT 'free',         -- free | starter | professional | enterprise
  created_at    TIMESTAMPTZ DEFAULT NOW(),
  updated_at    TIMESTAMPTZ DEFAULT NOW()
);

-- Row-Level Security
ALTER TABLE organizations ENABLE ROW LEVEL SECURITY;
CREATE POLICY organizations_isolation ON organizations
  USING (id = current_setting('app.current_org_id', true)::UUID);

-- Users
CREATE TABLE users (
  id            UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  org_id        UUID REFERENCES organizations(id) ON DELETE CASCADE,
  email         TEXT NOT NULL UNIQUE,
  password_hash TEXT NOT NULL,
  full_name     TEXT NOT NULL,
  phone         TEXT,                        -- encrypted at app layer
  nida_number   TEXT,                        -- encrypted at app layer
  role          TEXT NOT NULL,               -- founder | board_member | employee | investor | legal | hr | admin
  is_internal   BOOLEAN DEFAULT false,       -- true for MasterCap staff (admin panel users)
  mfa_secret    TEXT,                        -- TOTP secret, encrypted
  mfa_enabled   BOOLEAN DEFAULT false,
  last_login    TIMESTAMPTZ,
  created_at    TIMESTAMPTZ DEFAULT NOW()
);

ALTER TABLE users ENABLE ROW LEVEL SECURITY;
CREATE POLICY users_isolation ON users
  USING (
    COALESCE(current_setting('app.current_org_id', true), '') = ''
    OR org_id = current_setting('app.current_org_id', true)::UUID
    OR is_internal = true
  );

-- Share classes
CREATE TABLE share_classes (
  id            UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  org_id        UUID REFERENCES organizations(id) ON DELETE CASCADE,
  name          TEXT NOT NULL,               -- Ordinary | Preference | Class A | etc.
  votes_per_share NUMERIC DEFAULT 1,
  liquidation_preference NUMERIC DEFAULT 1,
  par_value     NUMERIC(10,4),
  currency      TEXT DEFAULT 'USD',
  created_at    TIMESTAMPTZ DEFAULT NOW()
);

ALTER TABLE share_classes ENABLE ROW LEVEL SECURITY;
CREATE POLICY share_classes_isolation ON share_classes
  USING (org_id = current_setting('app.current_org_id', true)::UUID);

-- Shareholders (can be persons or entities)
CREATE TABLE shareholders (
  id            UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  org_id        UUID REFERENCES organizations(id) ON DELETE CASCADE,
  user_id       UUID REFERENCES users(id),   -- null if non-user shareholder
  full_name     TEXT NOT NULL,
  shareholder_type TEXT NOT NULL,            -- individual | corporate
  id_number     TEXT,                        -- encrypted — passport or national ID
  tin_number    TEXT,                        -- encrypted
  nationality   TEXT,
  address       TEXT,                        -- encrypted
  email         TEXT,
  is_ubo        BOOLEAN DEFAULT false,       -- Ultimate Beneficial Owner flag
  ubo_percentage NUMERIC(5,2),
  created_at    TIMESTAMPTZ DEFAULT NOW()
);

ALTER TABLE shareholders ENABLE ROW LEVEL SECURITY;
CREATE POLICY shareholders_isolation ON shareholders
  USING (org_id = current_setting('app.current_org_id', true)::UUID);

-- Share ledger (every share event)
CREATE TABLE share_transactions (
  id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  org_id          UUID REFERENCES organizations(id) ON DELETE CASCADE,
  transaction_type TEXT NOT NULL,            -- issue | transfer | cancellation | split | bonus
  share_class_id  UUID REFERENCES share_classes(id),
  from_shareholder_id UUID REFERENCES shareholders(id),
  to_shareholder_id UUID REFERENCES shareholders(id),
  quantity        NUMERIC(20,0) NOT NULL,
  price_per_share NUMERIC(20,6),
  currency        TEXT DEFAULT 'USD',
  exchange_rate   NUMERIC(10,4),             -- to TZS at time of transaction
  transaction_date DATE NOT NULL,
  resolution_id   UUID,                      -- links to board_resolutions
  stamp_duty_paid BOOLEAN DEFAULT false,
  stamp_duty_amount NUMERIC(12,2),
  gepg_control_number TEXT,
  notes           TEXT,
  created_by      UUID REFERENCES users(id),
  created_at      TIMESTAMPTZ DEFAULT NOW()
);

ALTER TABLE share_transactions ENABLE ROW LEVEL SECURITY;
CREATE POLICY share_transactions_isolation ON share_transactions
  USING (org_id = current_setting('app.current_org_id', true)::UUID);

-- ESOP grants
CREATE TABLE esop_grants (
  id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  org_id          UUID REFERENCES organizations(id) ON DELETE CASCADE,
  employee_id     UUID REFERENCES users(id),
  share_class_id  UUID REFERENCES share_classes(id),
  total_options   NUMERIC(20,0) NOT NULL,
  exercise_price  NUMERIC(20,6) NOT NULL,
  currency        TEXT DEFAULT 'USD',
  grant_date      DATE NOT NULL,
  cliff_months    INTEGER DEFAULT 12,
  vesting_months  INTEGER DEFAULT 48,
  expiry_date     DATE,
  status          TEXT DEFAULT 'active',     -- active | exercised | cancelled | expired
  created_at      TIMESTAMPTZ DEFAULT NOW()
);

ALTER TABLE esop_grants ENABLE ROW LEVEL SECURITY;
CREATE POLICY esop_grants_isolation ON esop_grants
  USING (org_id = current_setting('app.current_org_id', true)::UUID);

-- Directors and board
CREATE TABLE directors (
  id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  org_id          UUID REFERENCES organizations(id) ON DELETE CASCADE,
  shareholder_id  UUID REFERENCES shareholders(id), -- links director to shareholder record
  full_name       TEXT NOT NULL,                     -- encrypted at app layer
  director_type   TEXT NOT NULL,                     -- executive | non-executive | independent
  nationality     TEXT,                              -- encrypted at app layer
  nida_number     TEXT,                              -- encrypted at app layer
  appointment_date DATE NOT NULL,
  resignation_date DATE,
  status          TEXT DEFAULT 'active',             -- active | resigned
  is_chairman     BOOLEAN DEFAULT false,
  created_at      TIMESTAMPTZ DEFAULT NOW()
);

ALTER TABLE directors ENABLE ROW LEVEL SECURITY;
CREATE POLICY directors_isolation ON directors
  USING (org_id = current_setting('app.current_org_id', true)::UUID);

-- Committees
CREATE TABLE committees (
  id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  org_id          UUID REFERENCES organizations(id) ON DELETE CASCADE,
  name            TEXT NOT NULL,                     -- Audit | Risk | Remuneration | etc.
  description     TEXT,
  created_at      TIMESTAMPTZ DEFAULT NOW()
);

ALTER TABLE committees ENABLE ROW LEVEL SECURITY;
CREATE POLICY committees_isolation ON committees
  USING (org_id = current_setting('app.current_org_id', true)::UUID);

CREATE TABLE committee_members (
  id           UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  committee_id UUID REFERENCES committees(id) ON DELETE CASCADE,
  director_id  UUID REFERENCES directors(id) ON DELETE CASCADE,
  role         TEXT,                                 -- Chair | Member
  joined_at    TIMESTAMPTZ DEFAULT NOW(),
  left_at      TIMESTAMPTZ,
  UNIQUE (committee_id, director_id)
);

-- Resolutions
CREATE TABLE resolutions (
  id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  org_id          UUID REFERENCES organizations(id) ON DELETE CASCADE,
  resolution_type TEXT NOT NULL,                     -- ordinary | special | written
  title           TEXT NOT NULL,
  body_en         TEXT,
  body_sw         TEXT,
  passed_date     DATE,
  status          TEXT DEFAULT 'draft',              -- draft | passed | rejected
  proposed_by     UUID REFERENCES users(id),
  resolved_at     TIMESTAMPTZ,
  created_at      TIMESTAMPTZ DEFAULT NOW()
);

ALTER TABLE resolutions ENABLE ROW LEVEL SECURITY;
CREATE POLICY resolutions_isolation ON resolutions
  USING (org_id = current_setting('app.current_org_id', true)::UUID);

-- Document vault
CREATE TABLE documents (
  id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  org_id          UUID REFERENCES organizations(id) ON DELETE CASCADE,
  document_type   TEXT NOT NULL,             -- memarts | certificate | resolution | share_cert | license | tax_clearance | form_14b | other
  title           TEXT NOT NULL,
  file_path       TEXT NOT NULL,             -- MinIO object key
  file_size_bytes BIGINT,
  mime_type       TEXT,
  ocr_text        TEXT,                      -- extracted text for search
  is_stamped      BOOLEAN DEFAULT false,
  stamp_date      DATE,
  expires_at      DATE,                      -- for licenses, tax clearances
  linked_entity_type TEXT,                   -- shareholder | director | resolution | transaction
  linked_entity_id UUID,
  uploaded_by     UUID REFERENCES users(id),
  verified_by     UUID REFERENCES users(id),
  created_at      TIMESTAMPTZ DEFAULT NOW()
);

ALTER TABLE documents ENABLE ROW LEVEL SECURITY;
CREATE POLICY documents_isolation ON documents
  USING (org_id = current_setting('app.current_org_id', true)::UUID);

-- Immutable audit log
CREATE TABLE audit_log (
  id              BIGSERIAL PRIMARY KEY,
  org_id          UUID,
  user_id         UUID,
  action          TEXT NOT NULL,             -- create | update | delete | view | approve | reject
  entity_type     TEXT NOT NULL,
  entity_id       UUID,
  old_values      JSONB,
  new_values      JSONB,
  ip_address      TEXT,
  user_agent      TEXT,
  created_at      TIMESTAMPTZ DEFAULT NOW()
);
-- Audit log is append-only — no RLS delete policy, no update policy
ALTER TABLE audit_log ENABLE ROW LEVEL SECURITY;
CREATE POLICY audit_log_read ON audit_log FOR SELECT
  USING (org_id = current_setting('app.current_org_id', true)::UUID);
CREATE POLICY audit_log_insert ON audit_log
  FOR INSERT
  WITH CHECK (true);

-- Onboarding pipeline (internal admin)
CREATE TABLE onboarding_cases (
  id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  org_id          UUID REFERENCES organizations(id),
  stage           TEXT DEFAULT 'collection', -- collection | digitization | verification | live
  assigned_to     UUID REFERENCES users(id),
  notes           TEXT,
  created_at      TIMESTAMPTZ DEFAULT NOW(),
  updated_at      TIMESTAMPTZ DEFAULT NOW()
);

-- Compliance calendar
CREATE TABLE compliance_items (
  id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  org_id          UUID REFERENCES organizations(id) ON DELETE CASCADE,
  item_type       TEXT NOT NULL,             -- annual_return | business_license | tax_clearance | osha | ubo_filing
  due_date        DATE NOT NULL,
  status          TEXT DEFAULT 'pending',    -- pending | submitted | overdue | waived
  last_alert_sent TIMESTAMPTZ,
  created_at      TIMESTAMPTZ DEFAULT NOW()
);

ALTER TABLE compliance_items ENABLE ROW LEVEL SECURITY;
CREATE POLICY compliance_items_isolation ON compliance_items
  USING (org_id = current_setting('app.current_org_id', true)::UUID);

-- System configuration (admin-managed settings)
CREATE TABLE system_config (
  key                   TEXT PRIMARY KEY,
  stamp_duty_rate       NUMERIC(5,2) DEFAULT 1.0,
  cgt_resident_rate     NUMERIC(5,2) DEFAULT 10.0,
  cgt_non_resident_rate NUMERIC(5,2) DEFAULT 20.0,
  updated_at            TIMESTAMPTZ DEFAULT NOW()
);

-- Seed default config
INSERT INTO system_config (key) VALUES ('tax_rates');

-- BRELA registration data (synced from BRELA ORS)
CREATE TABLE brela_registrations (
  id                  UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  org_id              UUID REFERENCES organizations(id) ON DELETE CASCADE UNIQUE,
  company_name        TEXT,
  registration_number TEXT,
  incorporation_date  DATE,
  status              TEXT,           -- active | struck_off | dissolved | dormant
  share_capital       NUMERIC(20,2),
  last_synced_at      TIMESTAMPTZ DEFAULT NOW(),
  created_at          TIMESTAMPTZ DEFAULT NOW()
);

-- GePG payment tracking
CREATE TABLE gepg_payments (
  id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  org_id          UUID REFERENCES organizations(id) ON DELETE CASCADE,
  control_number  TEXT NOT NULL UNIQUE,
  amount          NUMERIC(20,2) NOT NULL,
  currency        TEXT DEFAULT 'TZS',
  description     TEXT,
  status          TEXT DEFAULT 'pending',  -- pending | paid | failed | expired
  paid_at         TIMESTAMPTZ,
  receipt_number  TEXT,
  transaction_id  UUID,                    -- links to share_transactions if stamp duty
  created_at      TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_gepg_payments_org ON gepg_payments(org_id);
CREATE INDEX idx_gepg_payments_status ON gepg_payments(status);
CREATE INDEX idx_brela_registrations_org ON brela_registrations(org_id);

-- Indexes for common queries
CREATE INDEX idx_users_org_id ON users(org_id);
CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_share_classes_org_id ON share_classes(org_id);
CREATE INDEX idx_shareholders_org_id ON shareholders(org_id);
CREATE INDEX idx_share_transactions_org_id ON share_transactions(org_id);
CREATE INDEX idx_share_transactions_date ON share_transactions(org_id, transaction_date);
CREATE INDEX idx_share_transactions_to_holder ON share_transactions(org_id, to_shareholder_id, share_class_id)
  WHERE to_shareholder_id IS NOT NULL;
CREATE INDEX idx_share_transactions_from_holder ON share_transactions(org_id, from_shareholder_id, share_class_id)
  WHERE from_shareholder_id IS NOT NULL;
CREATE INDEX idx_share_transactions_org_created ON share_transactions(org_id, created_at DESC);
CREATE INDEX idx_esop_grants_org_id ON esop_grants(org_id);
CREATE INDEX idx_esop_grants_employee ON esop_grants(employee_id);
CREATE INDEX idx_esop_grants_org_grant_date ON esop_grants(org_id, grant_date DESC);
CREATE INDEX idx_directors_org_id ON directors(org_id);
CREATE INDEX idx_directors_org_active ON directors(org_id, appointment_date) WHERE resignation_date IS NULL;
CREATE INDEX idx_resolutions_org_id ON resolutions(org_id);
CREATE INDEX idx_resolutions_org_created ON resolutions(org_id, created_at DESC);
CREATE INDEX idx_committees_org_id ON committees(org_id);
CREATE INDEX idx_committee_members_committee ON committee_members(committee_id);
CREATE INDEX idx_documents_org_id ON documents(org_id);
CREATE INDEX idx_documents_type ON documents(org_id, document_type);
CREATE INDEX idx_documents_org_created ON documents(org_id, created_at DESC);
CREATE INDEX idx_audit_log_org_id ON audit_log(org_id);
CREATE INDEX idx_audit_log_entity ON audit_log(entity_type, entity_id);
CREATE INDEX idx_audit_log_org_created ON audit_log(org_id, created_at DESC);
CREATE INDEX idx_compliance_items_org_id ON compliance_items(org_id);
CREATE INDEX idx_compliance_items_due ON compliance_items(org_id, due_date);
CREATE INDEX idx_compliance_items_org_status_due ON compliance_items(org_id, status, due_date);
CREATE INDEX idx_onboarding_cases_stage ON onboarding_cases(stage);
CREATE INDEX idx_onboarding_cases_org ON onboarding_cases(org_id);
CREATE INDEX idx_onboarding_cases_stage_updated ON onboarding_cases(stage, updated_at DESC);

-- Grants for application DB user (POSTGRES_USER / mastercap in Docker)
DO $$
BEGIN
  IF EXISTS (SELECT FROM pg_roles WHERE rolname = 'mastercap') THEN
    GRANT USAGE ON SCHEMA public TO mastercap;
    GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO mastercap;
    GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO mastercap;
  END IF;
END
$$;

