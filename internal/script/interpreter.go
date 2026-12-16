package script

import (
	"fmt"
	"log"
	"strings"
)

// Interpreter is a port of WinPro lib/INTERPR (Interpr.cpp, variable.h).
type Interpreter struct {
	vars map[string]float64
}

func NewInterpreter() *Interpreter {
	return &Interpreter{vars: make(map[string]float64)}
}

func (i *Interpreter) Set(name string, value float64) {
	i.vars[strings.ToUpper(name)] = value
	log.Printf("[INTERPR] Set %s = %v", name, value)
}

func (i *Interpreter) Get(name string) (float64, bool) {
	v, ok := i.vars[strings.ToUpper(name)]
	return v, ok
}

func (i *Interpreter) Execute(line string) error {
	line = strings.TrimSpace(line)
	if line == "" || strings.HasPrefix(line, "NIL") {
		return nil
	}

	if strings.HasPrefix(line, "create=1") || strings.HasPrefix(line, "update=1") || strings.HasPrefix(line, "dict=1") {
		log.Printf("[INTERPR] DDL directive: %s", line)
		return nil
	}

	if idx := strings.Index(line, "="); idx > 0 {
		name := strings.TrimSpace(line[:idx])
		valStr := strings.TrimSpace(line[idx+1:])
		var val float64
		_, err := fmt.Sscanf(valStr, "%f", &val)
		if err != nil {
			return fmt.Errorf("cannot parse value %q", valStr)
		}
		i.Set(name, val)
		return nil
	}

	log.Printf("[INTERPR] Executed: %s", line)
	return nil
}