package rules_test

// ruleid: aegispay-go-math-rand-import
import (
	"context"
	"crypto/tls"
	"fmt"
	"math/rand"
	"net/http"
	"strings"
)

// ruleid: aegispay-go-float-monetary-field
type BadPayment struct {
	Amount float64
}

// ruleid: aegispay-go-float-monetary-field
type BadFee struct {
	Fee float32
}

// ok: aegispay-go-float-monetary-field
type GoodPayment struct {
	AmountCents int64
}

type dbStub interface {
	Query(ctx context.Context, sql string, args ...any)
}

func badExamples(ctx context.Context, db dbStub, userID string, parser interface{ ParseUnverified(string, any) }) {
	_ = rand.Int()

	// ruleid: aegispay-go-jwt-unsafe-none-or-unverified
	parser.ParseUnverified("tok", nil)

	// ruleid: aegispay-go-tls-insecure-config
	_ = &tls.Config{InsecureSkipVerify: true}

	cfg := &tls.Config{MinVersion: tls.VersionTLS13}
	// ruleid: aegispay-go-tls-insecure-config
	cfg.InsecureSkipVerify = true

	// ruleid: aegispay-go-tls-insecure-config
	_ = &tls.Config{MinVersion: tls.VersionTLS10}

	// ok: aegispay-go-tls-insecure-config
	_ = &tls.Config{MinVersion: tls.VersionTLS13}

	// ruleid: aegispay-go-sql-injection-taint
	db.Query(ctx, fmt.Sprintf("SELECT * FROM accounts WHERE id = '%s'", userID))

	qVar := fmt.Sprintf("SELECT * FROM accounts WHERE id = '%s'", userID)
	// ruleid: aegispay-go-sql-injection-taint
	db.Query(ctx, qVar)

	qConcat := "SELECT * FROM accounts WHERE id = '" + userID + "'"
	// ruleid: aegispay-go-sql-injection-taint
	db.Query(ctx, qConcat)

	var sb strings.Builder
	sb.WriteString("SELECT * FROM accounts WHERE id = '" + userID + "'")
	// ruleid: aegispay-go-sql-injection-taint
	db.Query(ctx, sb.String())

	// ok: aegispay-go-sql-injection-taint
	db.Query(ctx, "SELECT * FROM accounts WHERE id = $1", userID)

	const safeTable = "accounts"
	// ok: aegispay-go-sql-injection-taint
	db.Query(ctx, fmt.Sprintf("SELECT * FROM %s WHERE id = $1", safeTable), userID)

	// ruleid: aegispay-go-http-listen-no-timeouts
	_ = http.ListenAndServe(":8080", nil)

	// ruleid: aegispay-go-http-listen-no-timeouts
	_ = http.ListenAndServeTLS(":8443", "cert.pem", "key.pem", nil)
}
