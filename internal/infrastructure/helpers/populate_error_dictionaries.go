package apihelpers

import (
	apierror "transaction-service/internal/infrastructure/errors"
	pkgerror "transaction-service/pkg/errors"

	"github.com/sirupsen/logrus"
)

func PopulateErrorDicts() map[string]*pkgerror.Error {
	errs := map[string]*pkgerror.Error{}

	// for item, err := range apierror.AppErrorDicts() {
	// 	if errs[item] == nil {
	// 		errs[item] = err
	// 	} else {
	// 		errs[item] = err
	// 		logrus.Warnf("Error dicts with code %+v was overriden on HTTP error", item)
	// 	}
	// }

	for item, err := range apierror.DataErrorDicts() {
		if errs[item] == nil {
			errs[item] = err
		} else {
			errs[item] = err
			logrus.Warnf("Error dicts with code %+v was overriden on HTTP error", item)
		}
	}

	for item, err := range apierror.InfraErrorDicts() {
		if errs[item] == nil {
			errs[item] = err
		} else {
			errs[item] = err
			logrus.Warnf("Error dicts with code %+v was overriden on HTTP error", item)
		}
	}

	for item, err := range apierror.InterfaceErrorDicts() {
		if errs[item] == nil {
			errs[item] = err
		} else {
			errs[item] = err
			logrus.Warnf("Error dicts with code %+v was overriden on HTTP error", item)
		}
	}

	return errs
}
