BEGIN;

-- =====================================================
-- REVENUE TYPES
-- =====================================================

INSERT INTO revenue_type (
    revenue_code,
    name,
    category,
    gl_code,
    default_rate
)
VALUES
    ('BUS_LIC', 'Business Licence', 'TAX', '410001', 500),
    ('PROP_RATE', 'Property Rates', 'TAX', '410002', 1000),
    ('MKT_FEE', 'Market Fees', 'TAX', '410003', 50),
    ('WATER', 'Water Utility Billing', 'WATER', '420001', 0)
ON CONFLICT (revenue_code) DO NOTHING;


-- =====================================================
-- PAYERS
-- =====================================================

INSERT INTO payer (
    payer_id,
    payer_type,
    full_name,
    tin,
    phone,
    email
)
VALUES
    (
        '00000000-0000-4000-8000-000000000001',
        'INDIVIDUAL',
        'Demo Customer One',
        'TIN-DEMO-001',
        'TEST-PHONE-001',
        'customer1@example.test'
    ),
    (
        '00000000-0000-4000-8000-000000000002',
        'BUSINESS',
        'Demo Retail Company',
        'TIN-DEMO-002',
        'TEST-PHONE-002',
        'business@example.test'
    ),
    (
        '00000000-0000-4000-8000-000000000003',
        'INDIVIDUAL',
        'Demo Customer Three',
        'TIN-DEMO-003',
        'TEST-PHONE-003',
        'customer3@example.test'
    )
ON CONFLICT (payer_id) DO NOTHING;


-- =====================================================
-- WATER ACCOUNTS
-- =====================================================

INSERT INTO water_account (
    account_no,
    payer_id,
    meter_no,
    tariff_class
)
VALUES
    (
        'WA-001',
        '00000000-0000-4000-8000-000000000001',
        'MTR-001',
        'DOMESTIC'
    ),
    (
        'WA-002',
        '00000000-0000-4000-8000-000000000002',
        'MTR-002',
        'COMMERCIAL'
    ),
    (
        'WA-003',
        '00000000-0000-4000-8000-000000000003',
        'MTR-003',
        'DOMESTIC'
    )
ON CONFLICT (account_no) DO NOTHING;


-- =====================================================
-- DOMESTIC TARIFF
-- =====================================================

INSERT INTO tariff_plan (
    tariff_plan_id,
    name,
    tariff_class,
    currency,
    service_charge,
    effective_from
)
VALUES (
    '10000000-0000-4000-8000-000000000001',
    'Standard Domestic Tariff',
    'DOMESTIC',
    'USD',
    200,
    '2026-01-01'
)
ON CONFLICT (tariff_plan_id) DO NOTHING;

INSERT INTO tariff_tier (
    tariff_plan_id,
    lower_bound,
    upper_bound,
    rate
)
VALUES
    ('10000000-0000-4000-8000-000000000001', 0, 10, 50),
    ('10000000-0000-4000-8000-000000000001', 10, 30, 75),
    ('10000000-0000-4000-8000-000000000001', 30, NULL, 110)
ON CONFLICT (tariff_plan_id, lower_bound) DO NOTHING;


-- =====================================================
-- TAX ASSESSMENTS
-- =====================================================

INSERT INTO assessment (
    assessment_id,
    payer_id,
    revenue_code,
    control_number,
    amount_due,
    due_date,
    status
)
VALUES
    (
        '20000000-0000-4000-8000-000000000001',
        '00000000-0000-4000-8000-000000000002',
        'BUS_LIC',
        'CTRL-TAX-001',
        5000,
        '2026-03-31',
        'PART_PAID'
    ),
    (
        '20000000-0000-4000-8000-000000000002',
        '00000000-0000-4000-8000-000000000001',
        'PROP_RATE',
        'CTRL-TAX-002',
        10000,
        '2026-06-30',
        'OPEN'
    )
ON CONFLICT (assessment_id) DO NOTHING;


-- =====================================================
-- WATER ASSESSMENTS
-- =====================================================

INSERT INTO assessment (
    assessment_id,
    payer_id,
    revenue_code,
    water_account_no,
    control_number,
    amount_due,
    billing_month,
    tariff_class_snapshot,
    due_date,
    status
)
VALUES
    (
        '20000000-0000-4000-8000-000000000003',
        '00000000-0000-4000-8000-000000000001',
        'WATER',
        'WA-001',
        'CTRL-WATER-001',
        1500,
        '2026-01-01',
        'DOMESTIC',
        '2026-02-15',
        'PART_PAID'
    ),
    (
        '20000000-0000-4000-8000-000000000004',
        '00000000-0000-4000-8000-000000000002',
        'WATER',
        'WA-002',
        'CTRL-WATER-002',
        4000,
        '2026-01-01',
        'COMMERCIAL',
        '2026-02-15',
        'PART_PAID'
    ),
    (
        '20000000-0000-4000-8000-000000000005',
        '00000000-0000-4000-8000-000000000003',
        'WATER',
        'WA-003',
        'CTRL-WATER-003',
        2000,
        '2026-02-01',
        'DOMESTIC',
        '2026-03-15',
        'OPEN'
    )
ON CONFLICT (assessment_id) DO NOTHING;


-- =====================================================
-- PAYMENTS
-- =====================================================

INSERT INTO payment (
    payer_id,
    assessment_id,
    revenue_code,
    amount,
    currency,
    channel,
    provider,
    external_ref,
    status,
    paid_at
)
VALUES
    (
        '00000000-0000-4000-8000-000000000002',
        '20000000-0000-4000-8000-000000000001',
        'BUS_LIC',
        1000,
        'USD',
        'BANK',
        'MOCK_BANK',
        'BANK-DEMO-001',
        'SUCCESS',
        '2026-02-10T10:00:00Z'
    ),
    (
        '00000000-0000-4000-8000-000000000002',
        '20000000-0000-4000-8000-000000000001',
        'BUS_LIC',
        1500,
        'USD',
        'MOBILE_MONEY',
        'MOCK_MOBILE',
        'MOBILE-DEMO-001',
        'SUCCESS',
        '2026-05-10T10:00:00Z'
    ),
    (
        '00000000-0000-4000-8000-000000000001',
        '20000000-0000-4000-8000-000000000003',
        'WATER',
        500,
        'USD',
        'MOBILE_MONEY',
        'MOCK_MOBILE',
        'MOBILE-DEMO-002',
        'SUCCESS',
        '2026-02-05T10:00:00Z'
    ),
    (
        '00000000-0000-4000-8000-000000000002',
        '20000000-0000-4000-8000-000000000004',
        'WATER',
        2000,
        'USD',
        'BANK',
        'MOCK_BANK',
        'BANK-DEMO-002',
        'SUCCESS',
        '2026-07-05T10:00:00Z'
    )
ON CONFLICT (provider, external_ref) DO NOTHING;


-- =====================================================
-- METER READINGS
-- =====================================================

INSERT INTO meter_reading (
    meter_no,
    reading_date,
    reading_value,
    reading_type
)
VALUES
    ('MTR-001', '2026-01-01', 100, 'ACTUAL'),
    ('MTR-001', '2026-02-01', 120, 'ACTUAL'),
    ('MTR-001', '2026-03-01', 145, 'ACTUAL'),
    ('MTR-001', '2026-04-01', 160, 'ACTUAL')
ON CONFLICT (meter_no, reading_date) DO NOTHING;

COMMIT;