package regioncontracts

type Region struct {
	Code string `db:"code"`
	Name string `db:"name"`
}
