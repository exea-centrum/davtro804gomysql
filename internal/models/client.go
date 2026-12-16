package models

// Client maps from WinPro C++ structure InfoCli (data_struct.h).
type Client struct {
	Code       string  `db:"code" json:"code"`
	Nom        string  `db:"nom" json:"nom"`
	Adresse    string  `db:"adresse" json:"adresse"`
	Villelivr  string  `db:"villelivr" json:"villelivr"`
	Pays       string  `db:"pays" json:"pays"`
	Devise     string  `db:"devise" json:"devise"`
	Tarif      string  `db:"tarif" json:"tarif"`
	Categorie  string  `db:"categorie" json:"categorie"`
	Limcredit  int     `db:"limcredit" json:"limcredit"`
	Coeff      float64 `db:"coeff" json:"coeff"`
	Fraislivr  float64 `db:"fraislivr" json:"fraislivr"`
	Franco     float64 `db:"franco" json:"franco"`
	Email      string  `db:"email" json:"email"`
	Bloquer    bool    `db:"bloquer" json:"bloquer"`
	Sansvitre  bool    `db:"sansvitre" json:"sansvitre"`
	Clipasquet bool    `db:"clipasquet" json:"clipasquet"`
}