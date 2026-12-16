package models

// User maps from WinPro C++ structure InfoUsr (data_struct.h) — user + permissions.
type User struct {
	Code    string `db:"code" json:"code"`
	Pwd     string `db:"pwd" json:"-"`
	Optim   bool   `db:"optim" json:"optim"`
	Prepa   bool   `db:"prepa" json:"prepa"`
	Bordlivr bool  `db:"bordlivr" json:"bordlivr"`
	Facture bool   `db:"facture" json:"facture"`
	Commande bool  `db:"commande" json:"commande"`
	Commercial bool `db:"commercial" json:"commercial"`
	Production bool `db:"production" json:"production"`
	Admin    bool   `db:"admin" json:"admin"`
}