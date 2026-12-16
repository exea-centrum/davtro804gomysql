package models

// InfoCli maps from WinPro C++ structure InfoCli (data_struct.h).
type Client struct {
	Code       string   `db:"code" json:"code"`
	Categorie  string   `db:"categorie" json:"categorie"`
	Litiges    string   `db:"litiges" json:"litiges"`
	Info       [3]string `db:"info" json:"info"`
	Ruelivr    string   `db:"ruelivr" json:"ruelivr"`
	Rue2       string   `db:"rue2" json:"rue2"`
	Cplivr     string   `db:"cplivr" json:"cplivr"`
	Villelivr  string   `db:"villelivr" json:"villelivr"`
	Payslivr   string   `db:"payslivr" json:"payslivr"`
	Grpachat   string   `db:"grpachat" json:"grpachat"`
	Clilivc    string   `db:"clilivc" json:"clilivc"`
	Clifacc    string   `db:"clifacc" json:"clifacc"`
	Cdeok      string   `db:"cdeok" json:"cdeok"`
	Livok      string   `db:"livok" json:"livok"`
	Refok      string   `db:"refok" json:"refok"`
	Verrou     string   `db:"verrou" json:"verrou"`
	Langue     string   `db:"langue" json:"langue"`
	Devise     string   `db:"devise" json:"devise"`
	Titre      string   `db:"titre" json:"titre"`
	Logistique string   `db:"logistique" json:"logistique"`
	Condtransp string   `db:"condtransp" json:"condtransp"`
	Typetransp string   `db:"typetransp" json:"typetransp"`
	Adresse2   string   `db:"adresse2" json:"adresse2"`
	Nom        string   `db:"nom" json:"nom"`
	Adresse    string   `db:"adresse" json:"adresse"`
	Localite   string   `db:"localite" json:"localite"`
	Province   string   `db:"province" json:"province"`
	Prolivr      string   `db:"prolivr" json:"prolivr"`
	Pays       string   `db:"pays" json:"pays"`
	Numtva     string   `db:"numtva" json:"numtva"`
	Siret      string   `db:"siret" json:"siret"`
	Zip        string   `db:"zip" json:"zip"`
	Repres     string   `db:"repres" json:"repres"`
	Condition  string   `db:"condition" json:"condition"`
	Conditionnement string `db:"conditionnement" json:"conditionnement"`
	Zonelivr   string   `db:"zonelivr" json:"zonelivr"`
	Tva        string   `db:"tva" json:"tva"`
	Tarif      string   `db:"tarif" json:"tarif"`
	Email      string   `db:"email" json:"email"`
	Normevent  string   `db:"normevent" json:"normevent"`
	Normeverre string   `db:"normeverre" json:"normeverre"`
	Resp       string   `db:"resp" json:"resp"`
	Condit     string   `db:"condit" json:"condit"`
	Agencecom  string   `db:"agencecom" json:"agencecom"`
	Regioncom  string   `db:"regioncom" json:"regioncom"`
	Dwinprod   string   `db:"dwinprod" json:"dwinprod"`
	Fvit       string   `db:"fvit" json:"fvit"`

	Remminos   string `db:"remminos" json:"remminos"`
	Livraison  string `db:"livraison" json:"livraison"`
	Comment    string `db:"comment" json:"comment"`

	Dimvitre       bool `db:"dimvitre" json:"dimvitre"`
	Remrepere      bool `db:"remrepere" json:"remrepere"`
	Notenvdon      bool `db:"notenvdon" json:"notenvdon"`
	Vnotenvdon     bool `db:"vnotenvdon" json:"vnotenvdon"`
	Confdon        bool `db:"confdon" json:"confdon"`
	Vconfdon       bool `db:"vconfdon" json:"vconfdon"`
	Notenvliv      bool `db:"notenvliv" json:"notenvliv"`
	Vnotenvliv     bool `db:"vnotenvliv" json:"vnotenvliv"`
	Confliv        bool `db:"confliv" json:"confliv"`
	Vconfliv       bool `db:"vconfliv" json:"vconfliv"`
	Notenvfac      bool `db:"notenvfac" json:"notenvfac"`
	Vnotenvfac     bool `db:"vnotenvfac" json:"vnotenvfac"`
	Conffac        bool `db:"conffac" json:"conffac"`
	Vconffac       bool `db:"vconffac" json:"vconffac"`
	Bloque         bool `db:"bloque" json:"bloque"`
	Clipasquet     bool `db:"clipasquet" json:"clipasquet"`
	Acompte        bool `db:"acompte" json:"acompte"`
	Sansvitre      bool `db:"sansvitre" json:"sansvitre"`
	Deduitconf     bool `db:"deduitconf" json:"deduitconf"`
	Bloquer        bool `db:"bloquer" json:"bloquer"`
	Techf          bool `db:"techf" json:"techf"`

	Vuedessin    int   `db:"vuedessin" json:"vuedessin"`
	Limcredit    int   `db:"limcredit" json:"limcredit"`
	Modecalcul   int   `db:"modecalcul" json:"modecalcul"`
	Pdfmail      int   `db:"pdfmail" json:"pdfmail"`
	Msgclient    int   `db:"msgclient" json:"msgclient"`

	Remise       [3]float64 `db:"remise" json:"remise"`
	Coeffcess    [3]float64 `db:"coeffcess" json:"coeffcess"`
	Fraislivr    float64   `db:"fraislivr" json:"fraislivr"`
	Franco       float64   `db:"franco" json:"franco"`
	Coeff        float64   `db:"coeff" json:"coeff"`

	Tel          [3]string `db:"tel" json:"tel"`
	Fax          [3]string `db:"fax" json:"fax"`
	Rib          [3]string `db:"rib" json:"rib"`
}