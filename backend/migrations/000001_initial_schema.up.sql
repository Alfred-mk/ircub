BEGIN;

-- =====================================================
-- 1. PAYER REGISTRY
-- =====================================================

CREATE TABLE payer (
    payer_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    payer_type VARCHAR(20) NOT NULL
        CHECK (payer_type IN ('INDIVIDUAL', 'BUSINESS')),

    full_name VARCHAR(255) NOT NULL,
    tin VARCHAR(50) NOT NULL UNIQUE,
    national_id VARCHAR(100),
    phone VARCHAR(30),
    email VARCHAR(255),
    address TEXT,

    is_active BOOLEAN NOT NULL DEFAULT TRUE,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_payer_phone ON payer(phone);
CREATE INDEX idx_payer_email ON payer(LOWER(email));
CREATE INDEX idx_payer_national_id ON payer(national_id);


-- =====================================================
-- 2. REVENUE TYPES
-- =====================================================

CREATE TABLE revenue_type (
    revenue_code VARCHAR(30) PRIMARY KEY,
    name VARCHAR(150) NOT NULL,

    category VARCHAR(10) NOT NULL
        CHECK (category IN ('TAX', 'WATER')),

    gl_code VARCHAR(50) NOT NULL,

    default_rate NUMERIC(18, 4) NOT NULL DEFAULT 0
        CHECK (default_rate >= 0),

    is_active BOOLEAN NOT NULL DEFAULT TRUE,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);


-- =====================================================
-- 3. WATER ACCOUNTS
-- =====================================================

CREATE TABLE water_account (
    account_no VARCHAR(50) PRIMARY KEY,

    payer_id UUID NOT NULL
        REFERENCES payer(payer_id),

    meter_no VARCHAR(50) NOT NULL UNIQUE,

    meter_digits SMALLINT NOT NULL DEFAULT 5
        CHECK (meter_digits BETWEEN 1 AND 12),

    tariff_class VARCHAR(20) NOT NULL
        CHECK (
            tariff_class IN (
                'DOMESTIC',
                'COMMERCIAL',
                'INSTITUTIONAL'
            )
        ),

    status VARCHAR(20) NOT NULL DEFAULT 'ACTIVE'
        CHECK (
            status IN (
                'ACTIVE',
                'INACTIVE',
                'DISCONNECTED',
                'SUSPENDED'
            )
        ),

    installation_address TEXT,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    UNIQUE (account_no, payer_id)
);

CREATE INDEX idx_water_account_payer
    ON water_account(payer_id);

CREATE INDEX idx_water_account_tariff
    ON water_account(tariff_class);


-- =====================================================
-- 4. ASSESSMENTS
-- =====================================================

CREATE TABLE assessment (
    assessment_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    payer_id UUID NOT NULL
        REFERENCES payer(payer_id),

    revenue_code VARCHAR(30) NOT NULL
        REFERENCES revenue_type(revenue_code),

    water_account_no VARCHAR(50),

    control_number VARCHAR(100) NOT NULL UNIQUE,

    description TEXT,

    amount_due NUMERIC(18, 2) NOT NULL
        CHECK (amount_due > 0),

    penalty_amount NUMERIC(18, 2) NOT NULL DEFAULT 0
        CHECK (penalty_amount >= 0),

    currency VARCHAR(3) NOT NULL DEFAULT 'USD'
        CHECK (currency ~ '^[A-Z]{3}$'),

    billing_month DATE,
    tariff_class_snapshot VARCHAR(20),

    due_date DATE NOT NULL,

    status VARCHAR(20) NOT NULL DEFAULT 'OPEN'
        CHECK (
            status IN (
                'OPEN',
                'PART_PAID',
                'PAID',
                'CANCELLED'
            )
        ),

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CHECK (penalty_amount <= amount_due),

    CHECK (
        billing_month IS NULL
        OR EXTRACT(DAY FROM billing_month) = 1
    ),

    CHECK (
        (
            water_account_no IS NULL
            AND billing_month IS NULL
            AND tariff_class_snapshot IS NULL
        )
        OR
        (
            water_account_no IS NOT NULL
            AND billing_month IS NOT NULL
            AND tariff_class_snapshot IN (
                'DOMESTIC',
                'COMMERCIAL',
                'INSTITUTIONAL'
            )
            AND tariff_class_snapshot IS NOT NULL
        )
    ),

    FOREIGN KEY (water_account_no, payer_id)
        REFERENCES water_account(account_no, payer_id),

    UNIQUE (assessment_id, payer_id, revenue_code)
);

CREATE INDEX idx_assessment_payer
    ON assessment(payer_id);

CREATE INDEX idx_assessment_revenue
    ON assessment(revenue_code);

CREATE INDEX idx_assessment_overdue
    ON assessment(due_date)
    WHERE status IN ('OPEN', 'PART_PAID');

CREATE INDEX idx_assessment_water_billing
    ON assessment(billing_month, tariff_class_snapshot)
    WHERE water_account_no IS NOT NULL;

-- Prevent duplicate monthly water bills.
CREATE UNIQUE INDEX uq_water_monthly_assessment
    ON assessment(water_account_no, billing_month)
    WHERE water_account_no IS NOT NULL
      AND status <> 'CANCELLED';


-- =====================================================
-- 5. PAYMENTS
-- =====================================================

CREATE TABLE payment (
    payment_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    payer_id UUID NOT NULL
        REFERENCES payer(payer_id),

    assessment_id UUID NOT NULL,

    revenue_code VARCHAR(30) NOT NULL
        REFERENCES revenue_type(revenue_code),

    amount NUMERIC(18, 2) NOT NULL
        CHECK (amount > 0),

    currency VARCHAR(3) NOT NULL
        CHECK (currency ~ '^[A-Z]{3}$'),

    exchange_rate NUMERIC(20, 8) NOT NULL DEFAULT 1
        CHECK (exchange_rate > 0),

    base_currency VARCHAR(3) NOT NULL DEFAULT 'USD'
        CHECK (base_currency ~ '^[A-Z]{3}$'),

    base_amount NUMERIC(18, 2)
        GENERATED ALWAYS AS (
            ROUND(amount * exchange_rate, 2)
        ) STORED,

    channel VARCHAR(20) NOT NULL
        CHECK (
            channel IN ('BANK', 'MOBILE_MONEY', 'CASH')
        ),

    provider VARCHAR(50) NOT NULL,

    external_ref VARCHAR(150) NOT NULL
        CHECK (LENGTH(TRIM(external_ref)) > 0),

    status VARCHAR(20) NOT NULL DEFAULT 'PENDING'
        CHECK (
            status IN (
                'PENDING',
                'SUCCESS',
                'FAILED',
                'REVERSED'
            )
        ),

    fmis_status VARCHAR(20) NOT NULL DEFAULT 'PENDING'
        CHECK (
            fmis_status IN (
                'PENDING',
                'POSTED',
                'FAILED',
                'REVERSED'
            )
        ),

    paid_at TIMESTAMPTZ NOT NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    UNIQUE (provider, external_ref),

    FOREIGN KEY (assessment_id, payer_id, revenue_code)
        REFERENCES assessment(
            assessment_id,
            payer_id,
            revenue_code
        ),

    CHECK (
        currency <> base_currency OR exchange_rate = 1
    ),

    CHECK (base_amount > 0)
);

CREATE INDEX idx_payment_assessment_success
    ON payment(assessment_id)
    INCLUDE (base_amount, paid_at, base_currency)
    WHERE status = 'SUCCESS';

CREATE INDEX idx_payment_payer
    ON payment(payer_id);

CREATE INDEX idx_payment_revenue_date
    ON payment(revenue_code, paid_at)
    INCLUDE (base_amount, base_currency)
    WHERE status = 'SUCCESS';

CREATE INDEX idx_payment_date_brin
    ON payment USING BRIN(paid_at);

CREATE INDEX idx_payment_fmis_pending
    ON payment(paid_at)
    WHERE status = 'SUCCESS'
      AND fmis_status = 'PENDING';


-- =====================================================
-- 6. METER READINGS
-- =====================================================

CREATE TABLE meter_reading (
    reading_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    meter_no VARCHAR(50) NOT NULL
        REFERENCES water_account(meter_no),

    reading_date DATE NOT NULL,

    reading_value NUMERIC(18, 3) NOT NULL
        CHECK (reading_value >= 0),

    reading_type VARCHAR(20) NOT NULL DEFAULT 'ACTUAL'
        CHECK (reading_type IN ('ACTUAL', 'ESTIMATED')),

    is_rollover BOOLEAN NOT NULL DEFAULT FALSE,
    is_replacement BOOLEAN NOT NULL DEFAULT FALSE,

    notes TEXT,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    UNIQUE (meter_no, reading_date),

    CHECK (NOT (is_rollover AND is_replacement))
);

CREATE INDEX idx_meter_actual_readings
    ON meter_reading(meter_no, reading_date DESC)
    WHERE reading_type = 'ACTUAL';


-- =====================================================
-- 7. PENALTY HISTORY
-- =====================================================

CREATE TABLE penalty_history (
    penalty_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    assessment_id UUID NOT NULL
        REFERENCES assessment(assessment_id),

    calculation_date DATE NOT NULL,

    months_overdue INTEGER NOT NULL
        CHECK (months_overdue > 0),

    unpaid_amount NUMERIC(18, 2) NOT NULL
        CHECK (unpaid_amount >= 0),

    previous_penalty NUMERIC(18, 2) NOT NULL
        CHECK (previous_penalty >= 0),

    calculated_penalty NUMERIC(18, 2) NOT NULL
        CHECK (calculated_penalty >= 0),

    adjustment NUMERIC(18, 2) NOT NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    UNIQUE (assessment_id, calculation_date)
);


-- =====================================================
-- 8. REJECTED PAYMENTS
-- =====================================================

CREATE TABLE payment_rejection (
    rejection_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    external_ref VARCHAR(150),
    provider VARCHAR(50),

    rejection_code VARCHAR(50) NOT NULL,
    rejection_reason TEXT NOT NULL,

    payload JSONB,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_payment_rejection_created
    ON payment_rejection(created_at DESC);


-- =====================================================
-- 9. TARIFF CONFIGURATION
-- =====================================================

CREATE TABLE tariff_plan (
    tariff_plan_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    name VARCHAR(150) NOT NULL,

    tariff_class VARCHAR(20) NOT NULL
        CHECK (
            tariff_class IN (
                'DOMESTIC',
                'COMMERCIAL',
                'INSTITUTIONAL'
            )
        ),

    currency VARCHAR(3) NOT NULL DEFAULT 'USD',

    service_charge NUMERIC(18, 2) NOT NULL
        CHECK (service_charge >= 0),

    effective_from DATE NOT NULL,
    effective_to DATE,

    is_active BOOLEAN NOT NULL DEFAULT TRUE,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CHECK (
        effective_to IS NULL
        OR effective_to > effective_from
    ),

    UNIQUE (tariff_class, effective_from)
);

CREATE TABLE tariff_tier (
    tariff_tier_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    tariff_plan_id UUID NOT NULL
        REFERENCES tariff_plan(tariff_plan_id),

    lower_bound NUMERIC(18, 3) NOT NULL
        CHECK (lower_bound >= 0),

    upper_bound NUMERIC(18, 3),

    rate NUMERIC(18, 4) NOT NULL
        CHECK (rate >= 0),

    CHECK (
        upper_bound IS NULL
        OR upper_bound > lower_bound
    ),

    UNIQUE (tariff_plan_id, lower_bound)
);

COMMIT;