package apihelpers

import "gorm.io/gorm"

func TransactionRelease(tx *gorm.DB, cause error) {
	if cause != nil {
		tx.Rollback()
		return
	}
	tx.Commit()
}
