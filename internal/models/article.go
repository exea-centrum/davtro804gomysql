package models

// Article maps from WinPro C++ structure InfoArt (data_struct.h).
type Article struct {
	Code         string   `db:"code" json:"code"`
	Descriptio   string   `db:"descriptio" json:"descriptio"`
	Categorie    string   `db:"categorie" json:"categorie"`
	Unite        string   `db:"unite" json:"unite"`
	Prcourant    float64  `db:"prcourant" json:"prcourant"`
	Prtarif      float64  `db:"prtarif" json:"prtarif"`
	Poids        float64  `db:"poids" json:"poids"`
	Marge        float64  `db:"marge" json:"marge"`
	Horsstock    bool     `db:"horsstock" json:"horsstock"`
	Compose      bool     `db:"compose" json:"compose"`
	Surmesure    bool     `db:"surmesure" json:"surmesure"`
	Xml          bool     `db:"xml" json:"xml"`
}