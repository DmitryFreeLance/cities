document.addEventListener("DOMContentLoaded", () => {
    const form = document.getElementById("searchForm");
    const fieldSelect = document.getElementById("field");
    const queryInput = document.getElementById("query");
    const tbody = document.getElementById("resultsBody");
    const status = document.getElementById("status");

    async function loadCities(event) {
        if (event) {
            event.preventDefault();
        }

        const field = fieldSelect.value;
        const q = queryInput.value.trim();

        const params = new URLSearchParams();
        if (field) params.set("field", field);
        if (q) params.set("q", q);

        status.textContent = "Загрузка...";

        try {
            const response = await fetch("/api/cities?" + params.toString());
            if (!response.ok) {
                status.textContent = "Ошибка сервера: " + response.status;
                return;
            }

            const data = await response.json();
            tbody.innerHTML = "";

            if (!Array.isArray(data) || data.length === 0) {
                status.textContent = "Ничего не найдено.";
                return;
            }

            status.textContent = `Найдено городов: ${data.length}`;

            for (const city of data) {
                const tr = document.createElement("tr");
                tr.innerHTML = `
                    <td>${city.name}</td>
                    <td>${city.region}</td>
                    <td>${city.distance_km}</td>
                    <td>${Number(city.population_mln).toFixed(2)}</td>
                `;
                tbody.appendChild(tr);
            }
        } catch (err) {
            console.error(err);
            status.textContent = "Не удалось выполнить запрос.";
        }
    }

    form.addEventListener("submit", loadCities);

    loadCities();
});