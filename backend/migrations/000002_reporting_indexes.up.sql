CREATE INDEX idx_payment_reporting
ON payment (
    base_currency,
    paid_at,
    revenue_code
)
INCLUDE (base_amount)
WHERE status = 'SUCCESS';