package usecase

import (
	"transaction-service/internal/domain/entities"
	"transaction-service/internal/domain/enums"
	"transaction-service/internal/domain/repository"
	"transaction-service/internal/infrastructure/errors"
	apihelpers "transaction-service/internal/infrastructure/helpers"
	"transaction-service/internal/interface/presenters/request"
	pkgerror "transaction-service/pkg/errors"

	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
)

type IWalletUsecase interface {
	CreateWallet(ctx *gin.Context, req request.CreateWalletRequest) error
	TopUp(ctx *gin.Context, req request.TopUpRequest) error
	Payment(ctx *gin.Context, req request.PaymentRequest) error
	Transfer(ctx *gin.Context, req request.TransferRequest) error
	Suspend(ctx *gin.Context, req request.SuspendRequest) error
	GetWallet(ctx *gin.Context, req request.GetWalletRequest) (*entities.WalletEntity, error)
}

type walletUsecase struct {
	userRepo   repository.IUserRepository
	walletRepo repository.IWalletRepository
}

func (u *walletUsecase) CreateWallet(ctx *gin.Context, req request.CreateWalletRequest) error {
	// Ambil data user dari context
	ctxVal, err := apihelpers.GetHeaderValue(ctx)
	if err != nil {
		return err
	}

	// Validasi kode currency
	enCurrency, err := enums.GetCurrencyEnum(req.Currency)
	if err != nil {
		return pkgerror.NewError(errors.ERROR_VALIDATE_ENUM_VALUE, nil)
	}

	// Cari wallet dengan UserID dan Currency tersebut sudah ada
	existingWallet, err := u.walletRepo.FindOne(ctx, repository.WalletRepoFilter{
		UserID:   ctxVal.TokenClaim.ID,
		Currency: enCurrency,
	})
	if err != nil {
		return pkgerror.NewError(errors.ERROR_VALIDATE_ENUM_VALUE, nil)
	}

	// Jika ditemukan, tolak pembuatan dompet baru
	if existingWallet != nil {
		return pkgerror.NewError(errors.DATA_WALLET_IS_EXIST, nil)
	}

	// Buat entity wallet baru
	newWallet := entities.WalletEntity{
		UserID:   ctxVal.TokenClaim.ID,
		Currency: *enCurrency,
		Balance:  decimal.NewFromInt(0),
		Status:   enums.Active,
	}

	// Simpan wallet ke dalam table
	err = u.walletRepo.Persist(ctx, newWallet)
	if err != nil {
		return pkgerror.NewError(errors.REPOSITORY_SAVE_ERROR, nil)
	}

	return nil
}

func (u *walletUsecase) TopUp(ctx *gin.Context, req request.TopUpRequest) error {
	// Pembulatan amount
	amount := req.Amount.Round(2)

	// Mendapatkan data wallet
	enWallet, err := u.walletRepo.FindOne(
		ctx.Request.Context(),
		repository.WalletRepoFilter{
			ID: req.WalletID,
		},
	)
	if err != nil {
		return pkgerror.NewError(errors.REPOSITORY_GET_ERROR, nil)
	}

	// Jika data wallet tidak ditemukan
	if enWallet == nil {
		return pkgerror.NewError(errors.WALLET_NOT_FOUND, nil)
	}

	// Check status wallet (SUSPEND)
	if enWallet.Status.GetCode() == enums.Suspend.GetCode() {
		return pkgerror.NewError(errors.SUSPENDED_WALLET, nil)
	}

	// Update jumlah saldo
	balanceBefore := enWallet.Balance
	balanceAfter := balanceBefore.Add(amount)
	enWallet.Balance = balanceAfter

	// Deklarasi entity ledger
	ledgerEntry := entities.LedgerEntryEntity{
		WalletID:       enWallet.ID,
		Amount:         amount,
		EntryType:      enums.TopUp,
		BalanceBefore:  balanceBefore,
		BalanceAfter:   balanceAfter,
		IdempotencyKey: req.IdempotencyKey, // Menangani permintaan duplikat
	}
	enWallet.LedgerEntries = append(enWallet.LedgerEntries, ledgerEntry)

	err = u.walletRepo.Persist(ctx, *enWallet)
	if err != nil {
		return pkgerror.NewError(errors.REPOSITORY_SAVE_ERROR, nil)
	}

	return nil
}

func (u *walletUsecase) Payment(ctx *gin.Context, req request.PaymentRequest) error {
	minUnit := decimal.NewFromFloat(0.01)
	if req.Amount.LessThan(minUnit) {
		return pkgerror.NewError(errors.INVALID_PAYMENT_AMOUNT, nil)
	}

	amount := req.Amount.Round(2)

	enWallet, err := u.walletRepo.FindOne(
		ctx,
		repository.WalletRepoFilter{
			ID: req.WalletID,
		},
	)
	if err != nil {
		return pkgerror.NewError(errors.REPOSITORY_GET_ERROR, nil)
	}
	if enWallet == nil {
		return pkgerror.NewError(errors.WALLET_NOT_FOUND, nil)
	}

	if enWallet.Status.GetCode() == enums.Suspend.GetCode() {
		return pkgerror.NewError(errors.SUSPENDED_WALLET, nil)
	}

	// Cek kecukupan balance
	if enWallet.Balance.LessThan(amount) {
		return pkgerror.NewError(errors.SUSPENDED_WALLET, nil)
	}

	balanceBefore := enWallet.Balance
	balanceAfter := balanceBefore.Sub(amount)
	enWallet.Balance = balanceAfter

	ledgerEntry := entities.LedgerEntryEntity{
		WalletID:       enWallet.ID,
		Amount:         amount.Neg(),
		EntryType:      enums.Payment,
		BalanceBefore:  balanceBefore,
		BalanceAfter:   balanceAfter,
		IdempotencyKey: req.IdempotencyKey,
	}
	enWallet.LedgerEntries = append(enWallet.LedgerEntries, ledgerEntry)

	err = u.walletRepo.Persist(
		ctx.Request.Context(),
		*enWallet,
	)
	if err != nil {
		return pkgerror.NewError(errors.REPOSITORY_SAVE_ERROR, nil)
	}

	return nil
}

func (u *walletUsecase) Transfer(ctx *gin.Context, req request.TransferRequest) error {
	if req.SourceWalletID == req.RecipientWalletID {
		return pkgerror.NewError(errors.INVALID_SAME_WALLET_TRANSFER, nil)
	}

	// Ambil data wallet
	mapWallet, err := u.walletRepo.FindManyMap(
		ctx.Request.Context(),
		repository.WalletRepoFilter{
			IDs: []uint64{
				req.SourceWalletID,
				req.RecipientWalletID,
			},
		},
	)
	if err != nil {
		return pkgerror.NewError(errors.REPOSITORY_GET_ERROR, nil)
	}

	enSourceWallet, sourceExist := mapWallet[req.SourceWalletID]
	enRecipientWallet, recipientExist := mapWallet[req.RecipientWalletID]

	if !sourceExist {
		return pkgerror.NewError(errors.SOURCE_WALLET_NOT_FOUND, nil)
	}

	if !recipientExist {
		return pkgerror.NewError(errors.RECIPIENT_WALLET_NOT_FOUND, nil)
	}

	// Cek currency harus sama
	if enSourceWallet.Currency != enRecipientWallet.Currency {
		return pkgerror.NewError(errors.CURRENCY_MISMATCH, nil)
	}

	// Cek status wallet harus aktif
	if enSourceWallet.Status == enums.Suspend {
		return pkgerror.NewError(errors.SUSPENDED_SOURCE_WALLET, nil)
	}

	if enRecipientWallet.Status == enums.Suspend {
		return pkgerror.NewError(errors.SUSPENDED_RECIPIENT_WALLET, nil)
	}

	// Cek kecukupan salso
	if enSourceWallet.Balance.LessThan(req.Amount) {
		return pkgerror.NewError(errors.INSUFFICIENT_BALANCE, nil)
	}

	sourceBalanceBefore := enSourceWallet.Balance
	sourceBalanceAfter := sourceBalanceBefore.Sub(req.Amount)
	enSourceWallet.Balance = sourceBalanceAfter
	sourceLedger := entities.LedgerEntryEntity{
		WalletID:       enSourceWallet.ID,
		Amount:         req.Amount.Neg(),
		EntryType:      enums.TransferOut,
		BalanceBefore:  sourceBalanceBefore,
		BalanceAfter:   sourceBalanceAfter,
		IdempotencyKey: req.IdempotencyKey,
	}
	enSourceWallet.LedgerEntries = append(enSourceWallet.LedgerEntries, sourceLedger)

	recipientBalanceBefore := enRecipientWallet.Balance
	recipientBalanceAfter := recipientBalanceBefore.Add(req.Amount)
	enRecipientWallet.Balance = recipientBalanceAfter
	recipientLedger := entities.LedgerEntryEntity{
		WalletID:       enRecipientWallet.ID,
		Amount:         req.Amount,
		EntryType:      enums.TransferIn,
		BalanceBefore:  recipientBalanceBefore,
		BalanceAfter:   recipientBalanceAfter,
		IdempotencyKey: req.IdempotencyKey,
	}
	enRecipientWallet.LedgerEntries = append(enRecipientWallet.LedgerEntries, recipientLedger)

	err = u.walletRepo.PersistMany(
		ctx.Request.Context(),
		[]entities.WalletEntity{
			enSourceWallet,
			enRecipientWallet,
		},
	)
	if err != nil {
		return pkgerror.NewError(errors.REPOSITORY_SAVE_ERROR, nil)
	}

	return nil
}

func (u *walletUsecase) Suspend(ctx *gin.Context, req request.SuspendRequest) error {
	ctxVal, err := apihelpers.GetHeaderValue(ctx)
	if err != nil {
		return err
	}

	enWallet, err := u.walletRepo.FindOne(
		ctx.Request.Context(),
		repository.WalletRepoFilter{
			ID:     req.WalletID,
			UserID: ctxVal.TokenClaim.ID,
		},
	)
	if err != nil {
		return pkgerror.NewError(errors.REPOSITORY_GET_ERROR, nil)
	}
	if enWallet == nil {
		return pkgerror.NewError(errors.WALLET_NOT_FOUND, nil)
	}

	if enWallet.Status == enums.Suspend {
		return pkgerror.NewError(errors.SUSPENDED_WALLET, nil)
	}

	enWallet.Status = enums.Suspend

	err = u.walletRepo.Persist(
		ctx.Request.Context(),
		*enWallet,
	)
	if err != nil {
		return pkgerror.NewError(errors.REPOSITORY_SAVE_ERROR, nil)
	}

	return nil
}

func (u *walletUsecase) GetWallet(ctx *gin.Context, req request.GetWalletRequest) (*entities.WalletEntity, error) {
	ctxVal, err := apihelpers.GetHeaderValue(ctx)
	if err != nil {
		return nil, err
	}

	enWallet, err := u.walletRepo.FindOne(
		ctx.Request.Context(),
		repository.WalletRepoFilter{
			ID:     req.WalletID,
			UserID: ctxVal.TokenClaim.ID,
		})
	if err != nil {
		return nil, pkgerror.NewError(errors.REPOSITORY_GET_ERROR, nil)
	}

	if enWallet == nil {
		return nil, pkgerror.NewError(errors.WALLET_NOT_FOUND, nil)
	}

	return enWallet, nil
}

func NewWalletUsecase(r repository.RepositoryModule) IWalletUsecase {
	return &walletUsecase{
		userRepo:   r.User,
		walletRepo: r.Wallet,
	}
}
