
# 🧪 testing-in-go

Este repositorio contiene ejemplos y prácticas de **testing en Go**.  
El objetivo es aprender a escribir pruebas unitarias, ejecutar tests y medir la cobertura del código.

---

## 📂 Estructura del proyecto

```
testing-in-go/
|   main.go
│   go.mod
│   README.md
│
└───mathutil/
    │   mathutil.go
    │   mathutil_test.go
└───tests/
    │   (archivos de prueba adicionales)
```

---

## 🧰 Comandos básicos de testing en Go

- **Ejecutar pruebas en el paquete actual**
  ```bash
  go test
  ```

- **Ejecutar pruebas en un subpaquete específico**
  ```bash
  go test ./mathutil
  ```

- **Ejecutar pruebas en todos los paquetes del módulo**
  ```bash
  go test ./...
  ```

- **Ejecutar pruebas con cobertura**
  ```bash
  go test -cover ./...
  ```

- **Generar reporte de cobertura detallado**
  ```bash
  go test -coverprofile=coverage.out ./...
  go tool cover -html=coverage.out
  ```
  Esto abre un informe en el navegador mostrando qué líneas están cubiertas (verde) y cuáles no (rojo).

---

## 🧑‍💻 Escribiendo tests en Go

Los tests en Go se definen en archivos que terminan con `_test.go`.  
Cada función de prueba debe comenzar con `Test` y recibir un parámetro de tipo `*testing.T`.

Ejemplo:

```go
package mathutil

import "testing"

// Test básico de la función Sum
func TestSum(t *testing.T) {
    got := Sum(2, 3)
    want := 5

    if got != want {
        t.Errorf("Sum(2,3) = %d; want %d", got, want)
    }
}
```

### 🔎 Explicación
- `package mathutil`: el paquete donde se define la prueba.
- `import "testing"`: se importa el paquete estándar de Go para testing.
- `func TestSum(t *testing.T)`: define una prueba unitaria.
- `t.Errorf(...)`: reporta un error si el resultado no coincide con lo esperado.

---

## 📊 Cobertura de código

La cobertura indica qué porcentaje del código fue ejecutado durante las pruebas.  
Ejemplo de salida:

```
ok      testing-in-go/mathutil   0.985s  coverage: 50.0% of statements
```

Esto significa que el 50% de las sentencias en `mathutil.go` fueron cubiertas por los tests.

### Vista HTML del reporte de cobertura

El comando `go tool cover -html=coverage.out` genera una vista interactiva en el navegador.  
Aquí se incluye una captura de ejemplo (`image.png`):

![Reporte de cobertura](image.png)

---

## 🚀 Buenas prácticas

- Escribir pruebas para cada función exportada.
- Cubrir casos normales, límites y errores.
- Usar `go test ./...` para asegurarse de que todos los paquetes se prueben.
- Revisar el reporte HTML de cobertura para identificar código sin test.

---

## 📌 Recursos útiles

- [Documentación oficial de testing en Go](https://pkg.go.dev/testing)
- [Go tool cover](https://pkg.go.dev/cmd/cover)

---