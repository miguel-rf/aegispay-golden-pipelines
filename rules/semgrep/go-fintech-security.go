package rules_test

import (
	"context"
	"crypto/tls"
	"fmt"
	// ruleid: aegispay-go-math-rand-import
	"math/rand"
	"net/http"
)

type BadPayment struct {
	// ruleid: aegispay-go-float-monetary-field
	Amount float64
}

type GoodPayment struct {
	// ok: aegispay-go-float-monetary-field
	AmountCents int64
}

type dbStub interface {
	Query(ctx context.Context, sql string, args ...any)
}

func badExamples(ctx context.Context, db dbStub, userID string, parser interface{ ParseUnverified(string, any) }) {
	_ = rand.Int()

	// ruleid: aegispay-go-jwt-unsafe-none-or-unverified
	parser.ParseUnverified("tok", nil)

	// ruleid: aegispay-go-tls-insecure-skip-verify
	_ = &tls.Config{InsecureSkipVerify: true}

	// ok: aegispay-go-tls-insecure-skip-verify
	_ = &tls.Config{MinVersion: tls.VersionTLS13}

	// ruleid: aegispay-go-sql-sprintf
	db.Query(ctx, fmt.Sprintf("SELECT * FROM accounts WHERE id = '%s'", userID))

	// ok: aegispay-go-sql-sprintf
	db.Query(ctx, "SELECT * FROM accounts WHERE id = $1", userID)

	// ruleid: aegispay-go-http-listen-no-timeouts
	_ = http.ListenAndServe(":8080", nil)
}
