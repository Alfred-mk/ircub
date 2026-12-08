CREATE OR REPLACE FUNCTION calculate_overdue_penalties(
    p_calculation_date DATE DEFAULT CURRENT_DATE
)
RETURNS TABLE (
    assessments_processed BIGINT,
    total_adjustment NUMERIC
)
LANGUAGE plpgsql
AS $$
DECLARE
    v_assessment RECORD;
    v_months INTEGER;
    v_paid NUMERIC(18, 2);
    v_unpaid NUMERIC(18, 2);
    v_rate NUMERIC;
    v_penalty NUMERIC(18, 2);
    v_adjustment NUMERIC(18, 2);

    v_processed BIGINT := 0;
    v_total_adjustment NUMERIC := 0;
BEGIN
    IF p_calculation_date IS NULL
       OR p_calculation_date > CURRENT_DATE THEN
        RAISE EXCEPTION 'Invalid penalty calculation date';
    END IF;

    FOR v_assessment IN
        SELECT a.*
        FROM assessment a
        WHERE a.status IN ('OPEN', 'PART_PAID')
          AND a.due_date < p_calculation_date
          AND a.created_at < (
              (p_calculation_date + 1)::TIMESTAMP
              AT TIME ZONE 'UTC'
          )
          AND NOT EXISTS (
              SELECT 1
              FROM penalty_history ph
              WHERE ph.assessment_id = a.assessment_id
                AND ph.calculation_date = p_calculation_date
          )
        ORDER BY a.assessment_id
        FOR UPDATE OF a
    LOOP

        -- Check again after obtaining the row lock.
        IF EXISTS (
            SELECT 1
            FROM penalty_history ph
            WHERE ph.assessment_id = v_assessment.assessment_id
              AND ph.calculation_date = p_calculation_date
        ) THEN
            CONTINUE;
        END IF;

        v_months :=
            EXTRACT(
                YEAR FROM AGE(
                    p_calculation_date,
                    v_assessment.due_date
                )
            )::INTEGER * 12
            +
            EXTRACT(
                MONTH FROM AGE(
                    p_calculation_date,
                    v_assessment.due_date
                )
            )::INTEGER;

        IF v_months <= 0 THEN
            CONTINUE;
        END IF;

        SELECT COALESCE(SUM(p.base_amount), 0)
        INTO v_paid
        FROM payment p
        WHERE p.assessment_id = v_assessment.assessment_id
          AND p.status = 'SUCCESS'
          AND p.base_currency = v_assessment.currency
          AND p.paid_at < (
              (p_calculation_date + 1)::TIMESTAMP
              AT TIME ZONE 'UTC'
          );

        v_unpaid := GREATEST(
            v_assessment.amount_due - v_paid,
            0
        );

        v_rate :=
            LEAST(v_months, 3) * 0.05
            + GREATEST(v_months - 3, 0) * 0.10;

        v_penalty := LEAST(
            v_assessment.amount_due,
            ROUND(v_unpaid * v_rate, 2)
        );

        v_adjustment :=
            v_penalty - v_assessment.penalty_amount;

        -- Database-enforced idempotency.
        INSERT INTO penalty_history (
            assessment_id,
            calculation_date,
            months_overdue,
            unpaid_amount,
            previous_penalty,
            calculated_penalty,
            adjustment
        )
        VALUES (
            v_assessment.assessment_id,
            p_calculation_date,
            v_months,
            v_unpaid,
            v_assessment.penalty_amount,
            v_penalty,
            v_adjustment
        )
        ON CONFLICT (
            assessment_id,
            calculation_date
        ) DO NOTHING;

        IF NOT FOUND THEN
            CONTINUE;
        END IF;

        UPDATE assessment
        SET
            penalty_amount = v_penalty,
            updated_at = NOW()
        WHERE assessment_id = v_assessment.assessment_id;

        v_processed := v_processed + 1;

        v_total_adjustment :=
            v_total_adjustment + v_adjustment;

    END LOOP;

    RETURN QUERY
    SELECT v_processed, v_total_adjustment;

END;
$$;