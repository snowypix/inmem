using System.Runtime.InteropServices;
using Microsoft.AspNetCore.Mvc;
using Microsoft.OpenApi.Models;

var builder = WebApplication.CreateBuilder(args);

builder.Services.AddOpenApi();
builder.Services.AddEndpointsApiExplorer();
builder.WebHost.UseUrls("http://0.0.0.0:5000");
builder.Services.AddSwaggerGen(options =>
{
    options.SwaggerDoc("v1", new OpenApiInfo
    {
        Title = "Weather API",
        Version = "v1"
    });
});

var app = builder.Build();

if (app.Environment.IsDevelopment())
{
    app.UseSwagger();
    app.UseSwaggerUI();
}

app.UseHttpsRedirection();

// In-memory collection of 100,000 records (realistic dataset)
var forecasts = GenerateWeatherData(100_000);

// Endpoint: /weatherforecast?summary=Rainy&minTemp=20&maxTemp=30
app.MapGet("/weatherforecast",
    ([FromQuery] string? summary, [FromQuery] int? min_temp, [FromQuery] int? max_temp) =>
{
    var span = CollectionsMarshal.AsSpan(forecasts);
    var results = new List<WeatherForecast>(span.Length / 10); // capacity hint

    int tempSum = 0;
    int matched = 0;

    for (int i = 0; i < span.Length; i++)
    {
        ref readonly var forecast = ref span[i];

        if (summary is not null && !forecast.Summary.Contains(summary, StringComparison.OrdinalIgnoreCase))
            continue;

        if (min_temp.HasValue && forecast.TemperatureC < min_temp.Value) continue;
        if (max_temp.HasValue && forecast.TemperatureC > max_temp.Value) continue;

        results.Add(forecast);
        tempSum += forecast.TemperatureC;
        matched++;
    }

    double avg = matched > 0 ? (double)tempSum / matched : 0;

    return Results.Ok(new WeatherResponse(results.Count, avg, results));
})
.WithName("GetWeatherForecast");
// .WithOpenApi(); // ⚠️ REMOVE for benchmarks


app.Run();

static List<WeatherForecast> GenerateWeatherData(int count)
{
    var summaries = new[] { "Sunny", "Cloudy", "Rainy", "Hot", "Windy", "Storm", "Snowy" };
    var rng = new Random(42);
    var list = new List<WeatherForecast>(count);
    for (int i = 0; i < count; i++)
    {
        list.Add(new WeatherForecast(
            DateOnly.FromDateTime(DateTime.Now.AddDays(i)),
            rng.Next(-10, 40),
            summaries[rng.Next(summaries.Length)]
        ));
    }

    return list;
}

public record struct WeatherForecast(DateOnly Date, int TemperatureC, string Summary);
public record WeatherResponse(int Count, double AverageTemperature, List<WeatherForecast> Data);
