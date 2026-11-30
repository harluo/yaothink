package kernel

type BalanceStatus uint8

const(
	BalanceStatusUnknown BalanceStatus = 0
	BalanceStatusSubcriptionCovered BalanceStatus = 1
	BalanceStatusSubcriptionError BalanceStatus = 2
	BalanceStatusBalanceCovered BalanceStatus = 3
	BalanceStatusBalanceError = 4
)
