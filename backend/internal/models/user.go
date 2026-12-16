package models

// InfoUsr maps from WinPro C++ structure InfoUsr (data_struct.h) — user + permissions.
type User struct {
	Code      string `db:"code" json:"code"`
	Pwd       string `db:"pwd" json:"-"`
	Helpfile  string `db:"helpfile" json:"helpfile"`
	Deliverpwd string `db:"deliverpwd" json:"-"`
	Signature string `db:"signature" json:"signature"`
	Formule   string `db:"formule" json:"formule"`
	Regioncom string `db:"regioncom" json:"regioncom"`
	Agencecom string `db:"agencecom" json:"agencecom"`
	Site      string `db:"site" json:"site"`
	Prefix    string `db:"prefix" json:"prefix"`
	Interprlan string `db:"interprlan" json:"interprlan"`
	Varlan    string `db:"varlan" json:"varlan"`

	// General permissions
	Data      bool `db:"data" json:"data"`
	Client    bool `db:"client" json:"client"`
	Prospect  bool `db:"prospect" json:"prospect"`
	User      bool `db:"user" json:"user"`
	Company   bool `db:"company" json:"company"`
	Parameter bool `db:"parameter" json:"parameter"`
	Reindex   bool `db:"reindex" json:"reindex"`
	Commande  bool `db:"commande" json:"commande"`
	Prixnet   bool `db:"prixnet" json:"prixnet"`
	Wpreport  bool `db:"wpreport" json:"wpreport"`
	Direction bool `db:"direction" json:"direction"`
	Valdates  bool `db:"valdates" json:"valdates"`
	Recap     bool `db:"recap" json:"recap"`
	Biblio    bool `db:"biblio" json:"biblio"`
	Config    bool `db:"config" json:"config"`

	// WinPro permissions
	Inventory   bool `db:"inventory" json:"inventory"`
	Technical   bool `db:"technical" json:"technical"`
	Marge       bool `db:"marge" json:"marge"`
	Tarif       bool `db:"tarif" json:"tarif"`
	Facture     bool `db:"facture" json:"facture"`
	Compta      bool `db:"compta" json:"compta"`
	Editconf    bool `db:"editconf" json:"editconf"`
	Envioconf   bool `db:"envioconf" json:"envioconf"`
	Retourconf  bool `db:"retourconf" json:"retourconf"`
	Cdevitrage  bool `db:"cdevitrage" json:"cdevitrage"`
	Optim       bool `db:"optim" json:"optim"`          // uprawnienie do optymalizacji
	Prepa       bool `db:"prepa" json:"prepa"`
	Bordlivr    bool `db:"bordlivr" json:"bordlivr"`
	Suspconf    bool `db:"suspconf" json:"suspconf"`
	Reoptim     bool `db:"reoptim" json:"reoptim"`
	Validconf   bool `db:"validconf" json:"validconf"`
	Taduction   bool `db:"traduction" json:"traduction"`
	Fourn       bool `db:"fourn" json:"fourn"`
	Panneau     bool `db:"panneau" json:"panneau"`
	Paravitre   bool `db:"paravitre" json:"paravitre"`
	Paralivr    bool `db:"paralivr" json:"paralivr"`
	Supprcde    bool `db:"supprcde" json:"supprcde"`
	Chgetat     bool `db:"chgetat" json:"chgetat"`
	Imprchev    bool `db:"imprchev" json:"imprchev"`
	Liaisonfou  bool `db:"liaisonfou" json:"liaisonfou"`
	Impfille    bool `db:"impfille" json:"impfille"`
	Imparch     bool `db:"imparch" json:"imparch"`
	Commercial  bool `db:"commercial" json:"commercial"`
	Confdates   bool `db:"confdates" json:"confdates"`
	Modifconf   bool `db:"modifconf" json:"modifconf"`
	Production  bool `db:"production" json:"production"`
	Scinder     bool `db:"scinder" json:"scinder"`
	Prene       bool `db:"prene" json:"prene"`
	Dirprod     bool `db:"dirprod" json:"dirprod"`
	Modifinfo   bool `db:"modifinfo" json:"modifinfo"`
	Modifdelai  bool `db:"modifdelai" json:"modifdelai"`
	Mesurage    bool `db:"mesurage" json:"mesurage"`
	Cdefou      bool `db:"cdefou" json:"cdefou"`
	Noteenvoi   bool `db:"noteenvoi" json:"noteenvoi"`

	Indent  int     `db:"indent" json:"indent"`
	Style   int     `db:"style" json:"style"`
	Chaine  int     `db:"chaine" json:"chaine"`
	Atelier int     `db:"atelier" json:"atelier"`

	Remisemax float64 `db:"remisemax" json:"remisemax"`
	Categcli  string  `db:"categcli" json:"categcli"`
}