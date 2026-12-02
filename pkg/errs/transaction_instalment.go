package errs

import "net/http"

// NormalSubcategoryTransactionInstalment is the error subcategory of transaction instalments.
// It uses a high number so it will not clash with subcategories added by the upstream project.
const NormalSubcategoryTransactionInstalment = 90

// Error codes related to transaction instalments
var (
	ErrTransactionInstalmentPlanIdInvalid           = NewNormalError(NormalSubcategoryTransactionInstalment, 0, http.StatusBadRequest, "instalment plan id is invalid")
	ErrTransactionInstalmentPlanNotFound            = NewNormalError(NormalSubcategoryTransactionInstalment, 1, http.StatusBadRequest, "instalment plan not found")
	ErrTransactionInstalmentOnlyForExpense          = NewNormalError(NormalSubcategoryTransactionInstalment, 2, http.StatusBadRequest, "only expenses can be paid in instalments")
	ErrTransactionInstalmentCountInvalid            = NewNormalError(NormalSubcategoryTransactionInstalment, 3, http.StatusBadRequest, "number of instalments is invalid")
	ErrTransactionInstalmentFrequencyInvalid        = NewNormalError(NormalSubcategoryTransactionInstalment, 4, http.StatusBadRequest, "instalment frequency is invalid")
	ErrTransactionInstalmentAmountTooSmall          = NewNormalError(NormalSubcategoryTransactionInstalment, 5, http.StatusBadRequest, "instalment total amount is too small")
	ErrTransactionInstalmentPlanAlreadySettled      = NewNormalError(NormalSubcategoryTransactionInstalment, 6, http.StatusBadRequest, "instalment plan has already been settled")
	ErrTransactionInstalmentNothingLeftToSettle     = NewNormalError(NormalSubcategoryTransactionInstalment, 7, http.StatusBadRequest, "there are no instalments left to settle after this date")
	ErrTransactionInstalmentSettlementAmountInvalid = NewNormalError(NormalSubcategoryTransactionInstalment, 8, http.StatusBadRequest, "settlement amount is invalid")
)
