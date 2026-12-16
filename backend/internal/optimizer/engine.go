package optimizer

import (
	"fmt"
	"log"
	"winpro-go-ts/backend/internal/models"
)

// Engine is a port of WinPro optimization core (BaseDlgOptimisation, dlgoptim, lancopti, PREPOPTI).
// It consumes OptimizationOrder + OptimizationPiece and produces OptimizationOutput (cutting lists).
type Engine struct {
	params *models.OptimizationParams
}

// NewEngine creates optimization engine with WinPro-compatible parameters.
func NewEngine(p *models.OptimizationParams) *Engine {
	return &Engine{params: p}
}

// Run performs profile/glass cutting optimization for a list of orders.
// This is a skeleton port of WinPro's Preparation() / Optimiser() / LancerOptimisation().
func (e *Engine) Run(orders []models.OptimizationOrder, pieces []models.OptimizationPiece) ([]models.OptimizationOutput, error) {
	log.Printf("Starting WinPro optimization engine for %d orders, %d pieces", len(orders), len(pieces))

	var outputs []models.OptimizationOutput

	for _, p := range pieces {
		out := models.OptimizationOutput{
			Article:     p.Article,
			Couleur:     p.Client,      // port: klient jako kolor domyślny (brak pola Couleur w minimalnym modelu)
			Profil:      p.Profil,
			Quantite:    float64(p.Quantite),
			Pu:          p.Pu,
			Dim:         p.Dim,
			Ral:         p.Ral,
			Tole:        p.Tole,
			Magasin:     int16(p.Casier), // port: casier jako magazyn
			Souslot:     p.Lot,           // port: lot jako souslot
			ParamComposant: 0,
		}

		// WinPro logic: apply optimization parameters (margins, intervals, regroupement)
		if e.params.Regroupement {
			out.Distance[0] = p.Dimension + e.params.MargeDroite
		} else {
			out.Distance[0] = p.Dimension
		}

		if e.params.Jeter {
			out.Forfait = p.Forfait + 0.5 // scrap allowance
		}

		outputs = append(outputs, out)
	}

	if len(outputs) == 0 {
		return nil, fmt.Errorf("no pieces to optimize")
	}

	log.Printf("Optimization complete: %d output pieces generated", len(outputs))
	return outputs, nil
}

// ValidateParams checks WinPro optimization constraints (lock.opt equivalent).
func (e *Engine) ValidateParams() error {
	if e.params.Largeur <= 0 || e.params.Hauteur <= 0 {
		return fmt.Errorf("invalid optimization dimensions: largeur=%v hauteur=%v", e.params.Largeur, e.params.Hauteur)
	}
	return nil
}