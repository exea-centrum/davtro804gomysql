package models

import "time"

// InfoCde maps from WinPro C++ structure InfoCde (commande_struct.h).
type Order struct {
	Recno     int       `db:"recno" json:"recno"`
	Numero    string    `db:"numero" json:"numero"`
	Client    string    `db:"client" json:"client"`
	Reference string    `db:"reference" json:"reference"`
	Dlivraison time.Time `db:"dlivraison" json:"dlivraison"`
	Date      time.Time `db:"date" json:"date"`
	Encodeur  string    `db:"encodeur" json:"encodeur"`
	Zonelivr  string    `db:"zonelivr" json:"zonelivr"`
	Equipe    string    `db:"equipe" json:"equipe"`
	Contact   string    `db:"contact" json:"contact"`
	Paiement  string    `db:"paiement" json:"paiement"`
	Devise    string    `db:"devise" json:"devise"`
	Tarif     string    `db:"tarif" json:"tarif"`
	Chantier  string    `db:"chantier" json:"chantier"`
	Repres    string    `db:"repres" json:"repres"`

	// Optimization flags (port from InfoCde: optimacc, optimantic, optimpreca)
	Optimacc  bool `db:"optimacc" json:"optimacc"`
	Optimantic bool `db:"optimantic" json:"optimantic"`
	Optimpreca bool `db:"optimpreca" json:"optimpreca"`

	// Financial
	Prixbrut   float64   `db:"prixbrut" json:"prixbrut"`
	Remise     [3]float64 `db:"remise" json:"remise"`
	Totfb      float64   `db:"totfb" json:"totfb"`
	Totconf    float64   `db:"totconf" json:"totconf"`
	Totht      float64   `db:"totht" json:"totht"`
	Pr         float64   `db:"pr" json:"pr"`
	Valchutes  float64   `db:"valchutes" json:"valchutes"`

	// State / workflow
	Etat      int    `db:"etat" json:"etat"`
	Etat3     int    `db:"etat3" json:"etat3"`
	Typecli   int    `db:"typecli" json:"typecli"`
	Nchassis  int    `db:"nchassis" json:"nchassis"`
	Lotlivr   int    `db:"lotlivr" json:"lotlivr"`
	Windowid  int    `db:"windowid" json:"windowid"`
	Nvantaux  int    `db:"nvantaux" json:"nvantaux"`
	Nvitr     int    `db:"nvitr" json:"nvitr"`
	Ntrav     int    `db:"ntrav" json:"ntrav"`
	Npann     int    `db:"npann" json:"npann"`
	Numne     int    `db:"numne" json:"numne"`
	Nfacture  int    `db:"nfacture" json:"nfacture"`
	Version   int    `db:"version" json:"version"`
	Typecde   int    `db:"typecde" json:"typecde"`
	Opttrav   int    `db:"opttrav" json:"opttrav"`
	Opportunit int   `db:"opportunit" json:"opportunit"`

	// Production & logistics
	Lprodcha  int    `db:"lprodcha" json:"lprodcha"`
	Lprodvol  int    `db:"lprodvol" json:"lprodvol"`
	Delaiprodc int   `db:"delaiprodc" json:"delaiprodc"`
	Delaiprodv int   `db:"delaiprodv" json:"delaiprodv"`
	Lotvolet  int    `db:"lotvolet" json:"lotvolet"`
	Casierdorm int   `db:"casierdorm" json:"casierdorm"`
	Casierouvr int   `db:"casierouvr" json:"casierouvr"`
	Casiervol int    `db:"casiervol" json:"casiervol"`
	Ncasiers  int    `db:"ncasiers" json:"ncasiers"`

	// Booleans
	Sansvitr   bool `db:"sansvitr" json:"sansvitr"`
	Planifie   bool `db:"planifie" json:"planifie"`
	Imprlivr   bool `db:"imprlivr" json:"imprlivr"`
	Arrondi    bool `db:"arrondi" json:"arrondi"`
	Memoprix   bool `db:"memoprix" json:"memoprix"`
	Commercial bool `db:"commercial" json:"commercial"`
	Verif      bool `db:"verif" json:"verif"`
	Averif     bool `db:"averif" json:"averif"`
	Imprime    bool `db:"imprime" json:"imprime"`
	Cdevitre   bool `db:"cdevitre" json:"cdevitre"`

	// Timestamps
	Debut     string `db:"debut" json:"debut"`
	Fin       string `db:"fin" json:"fin"`
	Dconfirme string `db:"dconfirme" json:"dconfirme"`
	Dateio    string `db:"dateio" json:"dateio"`
	Dcharge   string `db:"dcharge" json:"dcharge"`

	// Text fields
	Globalqst string `db:"globalqst" json:"globalqst"`
	Motif     string `db:"motif" json:"motif"`
	Notes     string `db:"notes" json:"notes"`
	Adresse   string `db:"adresse" json:"adresse"`
	Infoprod  string `db:"infoprod" json:"infoprod"`
	Msgerreur string `db:"msgerreur" json:"msgerreur"`

	// WinProD specific
	Lfourniss string `db:"lfourniss" json:"lfourniss"`
	Dfourniss string `db:"dfourniss" json:"dfourniss"`
	Numlogist int    `db:"numlogist" json:"numlogist"`
	Tarsys    float64 `db:"tarsys" json:"tarsys"`

	// EasyFlux (GT - 12/01/2009)
	ProdId   string `db:"prod_id" json:"prod_id"`
	ProdSite string `db:"prod_site" json:"prod_site"`
}