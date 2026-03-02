CREATE TABLE "ledger_entries"(
    "id" BIGSERIAL PRIMARY KEY NOT NULL,
    "wallet_id" BIGINT NOT NULL,
    "idempotency_key" VARCHAR(255) NOT NULL,
    "amount" NUMERIC(20, 2) NOT NULL,
    "entry_type" VARCHAR(255) CHECK ("entry_type" IN('TOPUP', 'PAYMENT', 'TRANSFER_OUT', 'TRANSFER_IN')) NOT NULL,
    "balance_before" NUMERIC(20, 2) NOT NULL,
    "balance_after" NUMERIC(20, 2) NOT NULL,
    "created_at" TIMESTAMP(0) WITHOUT TIME ZONE NOT NULL,
    "updated_at" TIMESTAMP(0) WITHOUT TIME ZONE NULL,
    "deleted_at" TIMESTAMP(0) WITHOUT TIME ZONE NULL,
	CONSTRAINT ledger_entries_unique UNIQUE (idempotency_key, entry_type),
	CONSTRAINT ledger_entries_wallet_id_foreign FOREIGN KEY (wallet_id) REFERENCES public.wallet(id)
);