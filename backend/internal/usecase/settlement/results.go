package settlement

import "cloudpsi-backend/internal/domain/entities"

type RegisterTxResult struct {
	Ledger      *entities.SettlementLedger      `json:"ledger"`
	Transaction *entities.SettlementTransaction `json:"transaction"`
}

type CounterpartySummary struct {
	CounterpartyID             string `json:"counterparty_id"`
	CounterpartyName           string `json:"counterparty_name"`
	OpenLedgerCount            int64  `json:"open_ledger_count"`
	ReceivableOpenLedgerCount  int64  `json:"receivable_open_ledger_count"`
	PayableOpenLedgerCount     int64  `json:"payable_open_ledger_count"`
	AmountDueCents             int64  `json:"amount_due_cents"`
	AmountSettledCents         int64  `json:"amount_settled_cents"`
	AmountOutstandingCents     int64  `json:"amount_outstanding_cents"`
	ReceivableDueCents         int64  `json:"receivable_due_cents"`
	ReceivableSettledCents     int64  `json:"receivable_settled_cents"`
	ReceivableOutstandingCents int64  `json:"receivable_outstanding_cents"`
	PayableDueCents            int64  `json:"payable_due_cents"`
	PayableSettledCents        int64  `json:"payable_settled_cents"`
	PayableOutstandingCents    int64  `json:"payable_outstanding_cents"`
	NetOutstandingCents        int64  `json:"net_outstanding_cents"`
}
