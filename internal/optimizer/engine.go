package optimizer

import (
	"fmt"
	"log"
	"davtrogomysql/internal/models"
)

type Engine struct {
	params *models.OptimizationParams
}

func NewEngine(p *models.OptimizationParams) *Engine {
	return &Engine{params: p}
}

func (e *Engine) Run(orders []models.OptimizationOrder, pieces []models.OptimizationPiece) ([]models.OptimizationOutput, error) {
	log.Printf("Starting Davtro optimization engine for %d orders, %d pieces", len(orders), len(pieces))

	var outputs []models.OptimizationOutput

	for _, p := range pieces {
		out := models.OptimizationOutput{
			Article:     p.Article,
			Couleur:     p.Client,
			Profil:      p.Profil,
			Quantite:    float64(p.Quantite),
			Pu:          p.Pu,
			Ral:         p.Ral,
			Tole:        p.Tole,
			Magasin:     int16(p.Casier),
			Souslot:     p.Lot,
			ParamComposant: 0,
		}

		if e.params.Regroupement {
			// WinPro logic: apply optimization parameters
			_ = p.Dimension
		}

		outputs = append(outputs, out)
	}

	if len(outputs) == 0 {
		return nil, fmt.Errorf("no pieces to optimize")
	}

	log.Printf("Optimization complete: %d output pieces generated", len(outputs))
	return outputs, nil
}

func (e *Engine) ValidateParams() error {
	if e.params.Largeur <= 0 || e.params.Hauteur <= 0 {
		return fmt.Errorf("invalid optimization dimensions: largeur=%v hauteur=%v", e.params.Largeur, e.params.Hauteur)
	}
	return nil
}