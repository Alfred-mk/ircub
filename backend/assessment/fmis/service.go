package fmis

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/shopspring/decimal"
)

func BuildJournal(
	date time.Time,
	currency string,
	bankGLCode string,
	collections []Collection,
) (Journal, error) {

	if len(collections) == 0 {
		return Journal{}, errors.New(
			"no collections to post",
		)
	}

	if bankGLCode == "" {
		return Journal{}, errors.New(
			"collection bank GL code is required",
		)
	}

	postingDate := date.Format("2006-01-02")

	journal := Journal{
		BatchID: fmt.Sprintf(
			"IRCUB-%s-%s",
			postingDate,
			currency,
		),
		PostingDate: postingDate,
		Currency:    currency,
	}

	total := decimal.Zero

	for _, collection := range collections {

		if collection.GLCode == "" {
			return Journal{}, fmt.Errorf(
				"missing GL mapping for %s",
				collection.RevenueCode,
			)
		}

		if !collection.Amount.IsPositive() {
			return Journal{}, errors.New(
				"collection amount must be positive",
			)
		}

		total = total.Add(collection.Amount)

		journal.Lines = append(
			journal.Lines,
			JournalLine{
				GLCode:      collection.GLCode,
				Description: collection.RevenueCode,
				Debit:       decimal.Zero,
				Credit:      collection.Amount,
			},
		)
	}

	bankLine := JournalLine{
		GLCode:      bankGLCode,
		Description: "Daily revenue collections",
		Debit:       total,
		Credit:      decimal.Zero,
	}

	journal.Lines = append(
		[]JournalLine{bankLine},
		journal.Lines...,
	)

	if err := ValidateJournal(journal); err != nil {
		return Journal{}, err
	}

	return journal, nil
}

func ValidateJournal(journal Journal) error {

	debits := decimal.Zero
	credits := decimal.Zero

	if len(journal.Lines) < 2 {
		return errors.New(
			"journal requires at least two lines",
		)
	}

	for _, line := range journal.Lines {

		if line.GLCode == "" {
			return errors.New("missing GL code")
		}

		if line.Debit.IsNegative() ||
			line.Credit.IsNegative() {
			return errors.New(
				"negative journal amount",
			)
		}

		// A line must contain either a debit or a credit.
		if line.Debit.IsPositive() ==
			line.Credit.IsPositive() {
			return errors.New(
				"invalid debit and credit combination",
			)
		}

		debits = debits.Add(line.Debit)
		credits = credits.Add(line.Credit)
	}

	if !debits.Equal(credits) {
		return fmt.Errorf(
			"unbalanced journal: debit=%s credit=%s",
			debits.String(),
			credits.String(),
		)
	}

	return nil
}

type JournalPoster interface {
	PostJournal(
		ctx context.Context,
		journal Journal,
	) (string, error)
}

func PostWithRetry(
	ctx context.Context,
	client JournalPoster,
	journal Journal,
) PostingResult {

	result := PostingResult{
		BatchID: journal.BatchID,
		Status:  "FAILED",
	}

	if err := ValidateJournal(journal); err != nil {
		result.Error = err.Error()
		return result
	}

	const maxAttempts = 3

	for attempt := 1; attempt <= maxAttempts; attempt++ {

		if err := ctx.Err(); err != nil {
			result.Error = err.Error()
			return result
		}

		result.Attempts = attempt

		reference, err := client.PostJournal(
			ctx,
			journal,
		)

		if err == nil {
			result.Status = "POSTED"
			result.FMISReference = reference
			result.Error = ""

			return result
		}

		result.Error = err.Error()

		if attempt == maxAttempts {
			break
		}

		delay := time.Second *
			time.Duration(1<<(attempt-1))

		timer := time.NewTimer(delay)

		select {
		case <-timer.C:

		case <-ctx.Done():
			timer.Stop()
			result.Error = ctx.Err().Error()
			return result
		}
	}

	return result
}
