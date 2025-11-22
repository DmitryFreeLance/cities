package main

import (
    "database/sql"
    "encoding/json"
    "fmt"
    "log"
    "net/http"
    "os"
    "strconv"

    _ "github.com/jackc/pgx/v5/stdlib"
)

type City struct {
    ID            int     `json:"id"`
    Name          string  `json:"name"`
    Region        string  `json:"region"`
    DistanceKm    int     `json:"distance_km"`
    PopulationMln float64 `json:"population_mln"`
}

var db *sql.DB

const baseQuery = `
SELECT c.id,
       cn.name AS city_name,
       r.name AS region_name,
       c.distance_to_moscow_km,
       c.population_mln
FROM cities c
JOIN city_names cn ON c.city_name_id = cn.id
JOIN regions r ON c.region_id = r.id
`

func main() {
    connStr := os.Getenv("DATABASE_URL")
    if connStr == "" {
        connStr = "postgres://cities_user:cities_password@localhost:5432/citiesdb?sslmode=disable"
    }

    var err error
    db, err = sql.Open("pgx", connStr)
    if err != nil {
        log.Fatalf("cannot open database: %v", err)
    }

    if err := db.Ping(); err != nil {
        log.Fatalf("cannot connect to database: %v", err)
    }

    http.HandleFunc("/api/cities", handleCities)
    http.HandleFunc("/", handleIndex)

    fs := http.FileServer(http.Dir("./static"))
    http.Handle("/static/", http.StripPrefix("/static/", fs))

    port := os.Getenv("PORT")
    if port == "" {
        port = "8080"
    }

    fmt.Printf("Server is running on http://localhost:%s\n", port)
    if err := http.ListenAndServe(":"+port, nil); err != nil {
        log.Fatal(err)
    }
}

func handleIndex(w http.ResponseWriter, r *http.Request) {
    if r.URL.Path != "/" {
        http.NotFound(w, r)
        return
    }
    http.ServeFile(w, r, "./static/index.html")
}

func handleCities(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json; charset=utf-8")

    field := r.URL.Query().Get("field")
    q := r.URL.Query().Get("q")

    query := baseQuery
    args := []any{}

    switch field {
    case "name":
        query += " WHERE cn.name ILIKE '%' || $1 || '%' "
        args = append(args, q)
    case "region":
        query += " WHERE r.name ILIKE '%' || $1 || '%' "
        args = append(args, q)
    case "distance":
        if q != "" {
            distance, err := strconv.Atoi(q)
            if err != nil {
                http.Error(w, "invalid distance", http.StatusBadRequest)
                return
            }
            query += " WHERE c.distance_to_moscow_km <= $1 "
            args = append(args, distance)
        }
    case "population":
        if q != "" {
            pop, err := strconv.ParseFloat(q, 64)
            if err != nil {
                http.Error(w, "invalid population", http.StatusBadRequest)
                return
            }
            query += " WHERE c.population_mln >= $1 "
            args = append(args, pop)
        }
    default:
        // no additional filter; return all cities
    }

    query += " ORDER BY cn.name;"

    rows, err := db.QueryContext(r.Context(), query, args...)
    if err != nil {
        log.Printf("query error: %v", err)
        http.Error(w, "database error", http.StatusInternalServerError)
        return
    }
    defer rows.Close()

    cities := []City{}
    for rows.Next() {
        var c City
        if err := rows.Scan(&c.ID, &c.Name, &c.Region, &c.DistanceKm, &c.PopulationMln); err != nil {
            log.Printf("scan error: %v", err)
            http.Error(w, "database error", http.StatusInternalServerError)
            return
        }
        cities = append(cities, c)
    }

    if err := rows.Err(); err != nil {
        log.Printf("rows error: %v", err)
        http.Error(w, "database error", http.StatusInternalServerError)
        return
    }

    if err := json.NewEncoder(w).Encode(cities); err != nil {
        log.Printf("encode error: %v", err)
    }
}
