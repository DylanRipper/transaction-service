CREATE TABLE "wallet"(
    "id" BIGSERIAL PRIMARY KEY NOT NULL,
    "user_id" BIGINT NOT NULL,
    "currency" VARCHAR(255) CHECK ("currency" IN('USD', 'EUR', 'IDR')) NOT NULL,
    "balance" NUMERIC(20, 2) NOT NULL,
    "status" VARCHAR(255) CHECK ("status" IN('ACTIVE', 'SUSPENDED')) NOT NULL,
    "created_at" TIMESTAMP(0) WITHOUT TIME ZONE NOT NULL,
    "updated_at" TIMESTAMP(0) WITHOUT TIME ZONE NULL,
    "deleted_at" TIMESTAMP(0) WITHOUT TIME ZONE NULL,
	CONSTRAINT wallet_user_id_foreign FOREIGN KEY (user_id) REFERENCES public."user"(id)
);