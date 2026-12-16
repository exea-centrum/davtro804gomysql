package models

import "time"

// PieceAOptimiser maps from WinPro C++ class PieceAOptimiser (BaseDlgOptimisation.h).
type OptimizationPiece struct {
	Dimension   float64 `json:"dimension"`
	Angle1      float64 `json:"angle1"`
	Angle2      float64 `json:"angle2"`
	Rayon       float64 `json:"rayon"`
	Pu          float64 `json:"pu"`
	Dim         [3]float64 `json:"dim"`
	Forfait     float64 `json:"forfait"`
	Quantite    int     `json:"quantite"`
	Position    int     `json:"position"`
	Sens        int     `json:"sens"`
	Nvantaux    int     `json:"nvantaux"`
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

// InfoOptimisationCommande maps from WinPro C++ class InfoOptimisationCommande (infopti.h).
type OptimizationOrder struct {
	Recno        int64     `db:"recno" json:"recno"`
	Cde          string    `db:"cde" json:"cde"`
	Client       string    `db:"client" json:"client"`
	Zone         string    `db:"zone" json:"zone"`
	Reference    string    `db:"reference" json:"reference"`
	Dlivraison   time.Time `db:"dlivraison" json:"dlivraison"`
	Debut        time.Time `db:"debut" json:"debut"`
	Semaine      int       `db:"semaine" json:"semaine"`
	Nchassis     int       `db:"nchassis" json:"nchassis"`
	Etat         int       `db:"etat" json:"etat"`
	Typecli      int       `db:"typecli" json:"typecli"`
	Rectangles   bool      `db:"rectangles" json:"rectangles"`
	NonRectangles bool     `db:"non_rectangles" json:"non_rectangles"`
	Portes       bool      `db:"portes" json:"portes"`
	Volets       bool      `db:"volets" json:"volets"`
	Accessoires  bool      `db:"accessoires" json:"accessoires"`
}

// ParametreOptimisation maps from WinPro C++ class ParametreOptimisation (paraopti.h).
type OptimizationParams struct {
	Largeur          float64 `db:"largeur" json:"largeur"`
	Hauteur          float64 `db:"hauteur" json:"hauteur"`
	IntervalleColonnes float64 `db:"intervalle_colonnes" json:"intervalle_colonnes"`
	IntervalleLignes  float64 `db:"intervalle_lignes" json:"intervalle_lignes"`
	MargeDroite       float64 `db:"marge_droite" json:"marge_droite"`
	MargeSuperieure   float64 `db:"marge_superieure" json:"marge_superieure"`
	NomClient    bool `db:"nom_client" json:"nom_client"`
	Symbole      bool `db:"symbole" json:"symbole"`
	Jeter        bool `db:"jeter" json:"jeter"`
	UnCadre      bool `db:"un_cadre" json:"un_cadre"`
	UnChassis    bool `db:"un_chassis" json:"un_chassis"`
	DimCadre     bool `db:"dim_cadre" json:"dim_cadre"`
	Refcli       bool `db:"refcli" json:"refcli"`
	Traverse     bool `db:"traverse" json:"traverse"`
	Periph       bool `db:"periph" json:"periph"`
	Regroupement bool `db:"regroupement" json:"regroupement"`
	Casier   int `db:"casier" json:"casier"`
	Colonnes int `db:"colonnes" json:"colonnes"`
	Vantaux  int `db:"vantaux" json:"vantaux"`
	Pieces   int `db:"pieces" json:"pieces"`
}

// InfoOptimisationChassis maps from WinPro C++ class InfoOptimisationChassis (infopti.h).
type OptimizationChassis struct {
	Recno       int64  `db:"recno" json:"recno"`
	Couleur     string `db:"couleur" json:"couleur"`
	Systeme     string `db:"systeme" json:"systeme"`
	TempsChassis int   `db:"temps_chassis" json:"temps_chassis"`
	TempsVolet  int    `db:"temps_volet" json:"temps_volet"`
	Type        int    `db:"type" json:"type"`
	Dormants    int    `db:"dormants" json:"dormants"`
	Vantaux     int    `db:"vantaux" json:"vantaux"`
	Vitrages    int    `db:"vitrages" json:"vitrages"`
	Panneaux    int    `db:"panneaux" json:"panneaux"`
	Traverses   int    `db:"traverses" json:"traverses"`
	Volets      int    `db:"volets" json:"volets"`
}

// OptimizationOutput maps from WinPro C++ class PieceASortir (BaseDlgOptimisation.h).
type OptimizationOutput struct {
	Quantite        float64   `json:"quantite"`
	Pu              float64   `json:"pu"`
	Dim             [3]float64 `json:"dim"`
	Ral             bool      `json:"ral"`
	Tole            bool      `json:"tole"`
	Forfait         float64   `json:"forfait"`
	RatioX          float64   `json:"ratio_x"`
	RatioY          float64   `json:"ratio_y"`
	Magasin         int16     `json:"magasin"`
	CatPoste        int16     `json:"cat_poste"`
	Souslot         int       `json:"souslot"`
	ParamComposant  int       `json:"param_composant"`

	Article          string    `db:"article" json:"article"`
	Couleur          string    `db:"couleur" json:"couleur"`
	CouleurInterieure string   `db:"couleur_interieure" json:"couleur_interieure"`
	Profil           string    `db:"profil" json:"profil"`
	Chassis          string    `db:"chassis" json:"chassis"`
	Commande         string    `db:"commande" json:"commande"`
	Distance         [10]float64 `json:"distance"`
	Angle            [10]float64 `json:"angle"`
}