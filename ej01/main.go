package main

import (
    "bufio"
    "fmt"
    "os"
    "strconv"
    "strings"

    "pspan03/ej01/task"
)

// Añadimos función polimórfica en main
func ImprimirDetalles(m task.Mostrable) {
    m.Mostrar()
}

func agregarTarea(lista []task.Tarea, titulo string) []task.Tarea {
    titulo = strings.TrimSpace(titulo)
    if titulo == "" {
        fmt.Println("El título no puede estar vacío.")
        return lista
    }
    nuevoID := len(lista) + 1
    nueva := task.Tarea{ID: nuevoID, Titulo: titulo, Completada: false}
    lista = append(lista, nueva)
    fmt.Println("Tarea agregada con ID:", nuevoID)
    return lista
}

func listar(lista []task.Tarea) {
    if len(lista) == 0 {
        fmt.Println("(no hay tareas todavía)")
        return
    }
    fmt.Println("--- Lista de tareas ---")
    for _, t := range lista {
        // Llamamos a la función local, no a task.ImprimirDetalles
        ImprimirDetalles(t)
    }
    fmt.Println("-----------------------")
}

func main() {
    scanner := bufio.NewScanner(os.Stdin)
    var lista []task.Tarea

    for {
        fmt.Print("\nEscribe un comando (listar | agregar | completar | salir): ")
        if !scanner.Scan() {
            fmt.Println("\nSaliendo (fin de entrada).")
            return
        }
        comando := strings.TrimSpace(scanner.Text())

        switch comando {
        case "listar":
            listar(lista)

        case "agregar":
            fmt.Print("Título de la nueva tarea: ")
            if !scanner.Scan() {
                fmt.Println("\nNo se pudo leer el título. Saliendo.")
                return
            }
            titulo := scanner.Text()
            lista = agregarTarea(lista, titulo)

        case "completar":
            if len(lista) == 0 {
                fmt.Println("No hay tareas para completar.")
                continue
            }
            fmt.Print("ID de la tarea a completar: ")
            if !scanner.Scan() {
                fmt.Println("\nNo se pudo leer el ID. Saliendo.")
                return
            }
            textoID := strings.TrimSpace(scanner.Text())
            id, err := strconv.Atoi(textoID)
            if err != nil {
                fmt.Println("ID no válido. Debe ser un número entero.")
                continue
            }
            encontrada := false
            for i := range lista {
                if lista[i].ID == id {
                    lista[i].MarcarCompletada()
                    fmt.Println("Tarea completada:", lista[i].Titulo)
                    encontrada = true
                    break
                }
            }
            if !encontrada {
                fmt.Println("No existe una tarea con ese ID.")
            }

        case "salir":
            fmt.Println("Hasta pronto")
            return

        default:
            fmt.Println("Comando no reconocido. Opciones: listar | agregar | completar | salir")
        }
    }
}
