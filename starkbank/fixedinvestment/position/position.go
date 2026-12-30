package position

//	FixedInvestment.Position struct
//
//	The FixedInvestment.Position struct displays the consolidated position of your
//	FixedInvestments between two dates. It is returned by FixedInvestment.Position().
//
//	Attributes (return-only):
//	- InitialNominalAmount [int]: Nominal amount invested at the start date, in cents. ex: 161265163 (= R$ 1,612,651.63)
//	- DepositedAmount [int]: Amount deposited into investments in the period, in cents. ex: 1900000 (= R$ 19,000.00)
//	- WithdrawnAmount [int]: Amount withdrawn from investments in the period, in cents. ex: 417054 (= R$ 4,170.54)
//	- YieldAmount [int]: Gross yield in the period, in cents. ex: 81894 (= R$ 818.94)
//	- FinalNominalAmount [int]: Nominal amount invested at the end date, in cents. ex: 162829295 (= R$ 1,628,292.95)
//	- IrPreview [int]: Preview of the income tax (IR) due, in cents. ex: 1256365 (= R$ 12,563.65)
//	- RegressiveAndFeePreview [int]: Preview of the regressive tax and fees due, in cents. ex: 3824 (= R$ 38.24)

type Position struct {
	InitialNominalAmount    int `json:",omitempty"`
	DepositedAmount         int `json:",omitempty"`
	WithdrawnAmount         int `json:",omitempty"`
	YieldAmount             int `json:",omitempty"`
	FinalNominalAmount      int `json:",omitempty"`
	IrPreview               int `json:",omitempty"`
	RegressiveAndFeePreview int `json:",omitempty"`
}
