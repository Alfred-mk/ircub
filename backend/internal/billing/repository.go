package billing

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"
)

var ErrTariffNotFound = errors.New("tariff plan not found")

type TariffRepository interface {
	GetEffectiveTariff(
		ctx context.Context,
		class TariffClass,
		billingDate time.Time,
	) (*TariffPlan, error)
}

type PostgresTariffRepository struct {
	db *pgxpool.Pool
}

func NewPostgresTariffRepository(
	db *pgxpool.Pool,
) *PostgresTariffRepository {

	return &PostgresTariffRepository{db: db}
}

func (r *PostgresTariffRepository) GetEffectiveTariff(
	ctx context.Context,
	class TariffClass,
	billingDate time.Time,
) (*TariffPlan, error) {

	const query = `
		SELECT
			tp.tariff_plan_id::TEXT,
			tp.name,
			tp.tariff_class,
			tp.currency,
			tp.service_charge::TEXT,
			tt.lower_bound::TEXT,
			tt.upper_bound::TEXT,
			tt.rate::TEXT
		FROM tariff_plan tp
		LEFT JOIN tariff_tier tt
			ON tt.tariff_plan_id = tp.tariff_plan_id
		WHERE tp.tariff_class = $1
		  AND tp.is_active = TRUE
		  AND tp.effective_from <= $2::DATE
		  AND (
			tp.effective_to IS NULL
			OR tp.effective_to > $2::DATE
		  )
		ORDER BY tt.lower_bound
	`

	rows, err := r.db.Query(
		ctx,
		query,
		string(class),
		billingDate.Format("2006-01-02"),
	)

	if err != nil {
		return nil, fmt.Errorf("query tariff plan: %w", err)
	}

	defer rows.Close()

	var plan *TariffPlan

	for rows.Next() {

		var (
			id, name, tariffClass, currency string
			serviceCharge                   string
			lowerBound, upperBound, rate    *string
		)

		err := rows.Scan(
			&id,
			&name,
			&tariffClass,
			&currency,
			&serviceCharge,
			&lowerBound,
			&upperBound,
			&rate,
		)

		if err != nil {
			return nil, fmt.Errorf("scan tariff plan: %w", err)
		}

		if plan == nil {
			charge, err := decimal.NewFromString(serviceCharge)
			if err != nil {
				return nil, fmt.Errorf("parse service charge: %w", err)
			}

			plan = &TariffPlan{
				ID:            id,
				Name:          name,
				Class:         TariffClass(tariffClass),
				Currency:      currency,
				ServiceCharge: charge,
				Tiers:         make([]TariffTier, 0),
			}
		}

		if plan.ID != id {
			return nil, fmt.Errorf(
				"%w: multiple effective tariff plans",
				ErrInvalidTariff,
			)
		}

		if lowerBound == nil || rate == nil {
			continue
		}

		lower, err := decimal.NewFromString(*lowerBound)
		if err != nil {
			return nil, fmt.Errorf("parse lower bound: %w", err)
		}

		tierRate, err := decimal.NewFromString(*rate)
		if err != nil {
			return nil, fmt.Errorf("parse tier rate: %w", err)
		}

		tier := TariffTier{
			LowerBound: lower,
			Rate:       tierRate,
		}

		if upperBound != nil {
			upper, err := decimal.NewFromString(*upperBound)
			if err != nil {
				return nil, fmt.Errorf("parse upper bound: %w", err)
			}

			tier.UpperBound = &upper
		}

		plan.Tiers = append(plan.Tiers, tier)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read tariff rows: %w", err)
	}

	if plan == nil {
		return nil, ErrTariffNotFound
	}

	if err := validateTariff(*plan); err != nil {
		return nil, err
	}

	return plan, nil
}

// Compile-time interface verification.
var _ TariffRepository = (*PostgresTariffRepository)(nil)

// Remove this import and declaration if pgx is not otherwise
// needed by future repository methods.
var _ = pgx.ErrNoRows
