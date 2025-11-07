package task

import "fmt"

// Interfaz exportada (con mayúscula)
type Mostrable interface {
    Mostrar()
}

// Struct exportado (con mayúscula)
type Tarea struct {
    ID         int
    Titulo     string
    Completada bool
}

// Método Mostrar() para cumplir la interfaz
func (t Tarea) Mostrar() {
    estado := "[ ]"
    if t.Completada {
        estado = "[X]"
    }
    fmt.Printf("ID: %d - %s %s\n", t.ID, estado, t.Titulo)
}

// Método con receptor de puntero para marcar completada
func (t *Tarea) MarcarCompletada() {
    t.Completada = true
}
