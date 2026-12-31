// API response envelope
export interface ApiResponse<T> {
  success: boolean;
  data: T;
  error: ApiErrorDetail | null;
  pagination?: Pagination;
}

export interface ApiErrorDetail {
  code: number;
  message: string;
  detail?: string;
}

export interface Pagination {
  page: number;
  per_page: number;
  total: number;
}

// Auth
export interface LoginRequest {
  email: string;
  password: string;
}

export interface LoginResponse {
  access_token: string;
  refresh_token: string;
  user: User;
  mfa_required?: boolean;
  mfa_user_id?: string;
}

export interface RegisterRequest {
  email: string;
  password: string;
  full_name: string;
  company_name: string;
  phone?: string;
}

export interface RegisterResponse {
  access_token: string;
  refresh_token: string;
  user: User;
  organization: {
    id: string;
    name: string;
  };
}

export interface MfaVerifyRequest {
  user_id: string;
  code: string;
}

export interface MfaVerifyResponse {
  access_token: string;
  refresh_token: string;
  user: User;
}

export interface RefreshTokenRequest {
  refresh_token: string;
}

export interface RefreshTokenResponse {
  access_token: string;
  refresh_token: string;
}

export interface UserResponse {
  user: User;
}

export interface User {
  id: string;
  org_id: string;
  email: string;
  full_name: string;
  role: UserRole;
  is_internal: boolean;
  mfa_enabled: boolean;
}

export type UserRole =
  | "founder"
  | "board_member"
  | "employee"
  | "investor"
  | "legal"
  | "hr"
  | "admin";

// Organization
export interface Organization {
  id: string;
  name: string;
  brela_number?: string;
  incorporation_date?: string;
  share_capital?: string;
  currency: string;
  status: string;
  plan: string;
}

// Equity
export interface ShareClass {
  id: string;
  org_id: string;
  name: string;
  votes_per_share: string;
  liquidation_preference: string;
  par_value?: string;
  currency: string;
}

export interface Shareholder {
  id: string;
  org_id: string;
  full_name: string;
  shareholder_type: "individual" | "corporate";
  nationality?: string;
  email?: string;
  is_ubo: boolean;
  ubo_percentage?: string;
}

export interface ShareTransaction {
  id: string;
  transaction_type: "issue" | "transfer" | "cancellation" | "split" | "bonus";
  share_class_id: string;
  from_shareholder_id?: string;
  to_shareholder_id?: string;
  quantity: string;
  price_per_share?: string;
  currency: string;
  exchange_rate?: string;
  transaction_date: string;
  resolution_id?: string;
  stamp_duty_paid: boolean;
  notes?: string;
}

export interface CapTableEntry {
  shareholder_id: string;
  full_name: string;
  shareholder_type: string;
  is_ubo: boolean;
  share_class_id: string;
  share_class_name: string;
  total_shares: string;
  par_value?: string;
  currency: string;
}

export interface CapTableResponse {
  entries: CapTableEntry[] | null;
  total_shares: string;
}

export interface ComplianceSummary {
  total: number;
  pending: number;
  submitted: number;
  overdue: number;
  waived: number;
}

export interface ComplianceStatusResponse {
  items: ComplianceItem[] | null;
  summary: ComplianceSummary;
}

// Governance
export interface Director {
  id: string;
  full_name: string;
  director_type: "executive" | "non-executive" | "independent";
  appointed_date: string;
  resigned_date?: string;
  nationality?: string;
  is_chairman: boolean;
}

export interface BoardCommittee {
  id: string;
  name: string;
  members: CommitteeMember[];
}

export interface CommitteeMember {
  director_id: string;
  full_name: string;
  role: string;
}

export interface BoardResolution {
  id: string;
  resolution_type: "ordinary" | "special" | "written";
  title: string;
  body_en?: string;
  body_sw?: string;
  passed_date?: string;
  status: "draft" | "passed" | "rejected";
}

// Documents
export interface Document {
  id: string;
  document_type: string;
  title: string;
  file_path: string;
  file_size_bytes?: number;
  mime_type?: string;
  ocr_text?: string;
  is_stamped: boolean;
  expires_at?: string;
  linked_entity_type?: string;
  linked_entity_id?: string;
}

// ESOP
export interface ESOPGrant {
  id: string;
  employee_id: string;
  employee_name?: string;
  share_class_id: string;
  share_class_name?: string;
  total_options: string;
  exercise_price: string;
  currency: string;
  grant_date: string;
  cliff_months: number;
  vesting_months: number;
  expiry_date?: string;
  status: "active" | "exercised" | "cancelled" | "expired";
}

// Compliance
export interface ComplianceItem {
  id: string;
  item_type: string;
  due_date: string;
  status: "pending" | "submitted" | "overdue" | "waived";
  last_alert_sent?: string;
}

export interface StampDutyCalculation {
  transfer_amount: number;
  duty_rate: number;
  duty_amount: number;
  currency: string;
}

// Admin
export interface OnboardingCase {
  id: string;
  org_id: string;
  org_name: string;
  stage: OnboardingStage;
  assigned_to?: string;
  assigned_name?: string;
  notes?: string;
  created_at: string;
  updated_at: string;
}

export type OnboardingStage =
  | "collection"
  | "digitization"
  | "verification"
  | "live";

export const ONBOARDING_STAGES: OnboardingStage[] = [
  "collection",
  "digitization",
  "verification",
  "live",
];

export interface PipelineBoard {
  collection: OnboardingCase[];
  digitization: OnboardingCase[];
  verification: OnboardingCase[];
  live: OnboardingCase[];
}

export interface TaxRateConfig {
  stamp_duty_rate: number;
  cgt_resident_rate: number;
  cgt_non_resident_rate: number;
}

export interface VerificationData {
  organization: VerificationOrg;
  documents: VerificationDoc[];
  brela_data: BRELAInfo | null;
}

export interface VerificationOrg {
  id: string;
  name: string;
  brela_number?: string;
  incorporation_date?: string;
  share_capital?: string;
  currency: string;
  status: string;
}

export interface VerificationDoc {
  id: string;
  document_type: string;
  title: string;
  file_path: string;
  mime_type?: string;
}

export interface BRELAInfo {
  company_name: string;
  registration_number: string;
  incorporation_date?: string;
  status: string;
  share_capital?: string;
}

export interface GePGEntry {
  id: string;
  control_number: string;
  org_id: string;
  org_name: string;
  amount: string;
  currency: string;
  status: string;
  created_at: string;
}
