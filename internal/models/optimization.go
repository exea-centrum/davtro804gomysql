package models

// OptimizationPiece maps from WinPro C++ class PieceAOptimiser (BaseDlgOptimisation.h).
type OptimizationPiece struct {
	Dimension   float64 `json:"dimension"`
	Angle1      float64 `json:"angle1"`
	Angle2      float64 `json:"angle2"`
	Rayon       float64 `json:"rayon"`
	Pu          float64 `json:"pu"`
	Quantite    int     `json:"quantite"`
	Position    int     `json:"position"`
	Sens        int     `json:"sens"`
	Lot         int     `json:"lot"`
	Casier      int     `json:"casier"`
	Palette     int     `json:"palette"`
	Scie        int     `json:"scie"`
	WinId       int64   `json:"win_id"`
	Tole   bool `json:"tole"`
	Cintre bool `json:"cintre"`
	Ral    bool `json:"ral"`
	Stkchute bool `json:"stkchute"`
	Commande  string `db:"commande" json:"commande"`
	Chassis   string `db:"chassis" json:"chassis"`
	Article   string `db:"article" json:"article"`
	Profil    string `db:"profil" json:"profil"`
	Client    string `db:"client" json:"client"`
	Numero    string `db:"numero" json:"numero"`
}

// OptimizationOrder maps from WinPro C++ class InfoOptimisationCommande (infopti.h).
type OptimizationOrder struct {
	Recno        int64     `db:"recno" json:"recno"`
	Cde          string    `db:"cde" json:"cde"`
	Client       string    `db:"client" json:"client"`
	Zone         string    `db:"zone" json:"zone"`
	Reference    string    `db:"reference" json:"reference"`
	Semaine      int       `db:"semaine" json:"semaine"`
	Nchassis     int       `db:"nchassis" json:"nchassis"`
	Etat         int       `db:"etat" json:"etat"`
	Typecli      int       `db:"typecli" json:"typecli"`
	Rectangles   bool      `db:"rectangles" json:"rectangles"`
	Portes       bool      `db:"portes" json:"portes"`
	Volets       bool      `db:"volets" json:"volets"`
	Accessoires  bool      `db:"accessoires" json:"accessoires"`
}

// OptimizationParams maps from WinPro C++ class ParametreOptimisation (paraopti.h).
type OptimizationParams struct {
	Largeur          float64 `db:"largeur" json:"largeur"`
	Hauteur          float64 `db:"hauteur" json:"hauteur"`
	MargeDroite       float64 `db:"marge_droite" json:"marge_droite"`
	MargeSuperieure   float64 `db:"marge_superieure" json:"marge_superieure"`
	Regroupement bool `db:"regroupement" json:"regroupement"`
	Jeter        bool `db:"jeter" json:"jeter"`
	Casier   int `db:"casier" json:"casier"`
	Colonnes int `db:"colonnes" json:"colonnes"`
	Vantaux  int `db:"vantaux" json:"vantaux"`
	Pieces   int `db:"pieces" json:"pieces"`
}

// OptimizationOutput maps from WinPro C++ class PieceASortir (BaseDlgOptimisation.h).
type OptimizationOutput struct {
	Quantite        float64   `json:"quantite"`
	Pu              float64   `json:"pu"`
	Ral             bool      `json:"ral"`
	Tole            bool      `json:"tole"`
	Forfait         float64   `json:"forfait"`
	Magasin         int16     `json:"magasin"`
	Souslot         int       `json:"souslot"`
	ParamComposant  int       `json:"param_composant"`
	Article          string    `db:"article" json:"article"`
	Couleur          string    `db:"couleur" json:"couleur"`
	Profil           string    `db:"profil" json:"profil"`
	Commande         string    `db:"commande" json:"commande"`
}