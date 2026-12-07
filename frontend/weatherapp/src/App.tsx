import { useState, useEffect } from 'react';
import './App.css';

type Weather = {
  temp: number;
  desc: string;
  icon: string;
  city: string;
};

type WeatherResponse = {
  name: string;
  main: { temp: number };
  weather: { main: string; icon: string }[];
};

function App() {
  const [cityInput, setCityInput] = useState('Almaty');
  const [city, setCity] = useState('Almaty');
  const [weather, setWeather] = useState<Weather | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    const key = import.meta.env.VITE_WEATHER_KEY;
    setLoading(true);
    setError(null);

    fetch(`https://api.openweathermap.org/data/2.5/weather?q=${encodeURIComponent(city)}&units=metric&appid=${key}`)
      .then(response => {
        if (!response.ok) {
          throw new Error('Город не найден или ошибка сети');
        }
        return response.json();
      })  
      .then((result: WeatherResponse) => {
        setWeather({
          temp: result.main.temp,
          desc: result.weather[0].main,
          icon: result.weather[0].icon,
          city: result.name,
        });
        setLoading(false);
      })
      .catch(err => {
        setError(err.message);
        setLoading(false);
      });
  }, [city]);

  const handleSearch = (e: React.FormEvent) => {
    e.preventDefault();
    if (!cityInput.trim()) return;
    setCity(cityInput);
  };

  return (
    <div style={{ padding: '20px', fontFamily: 'Arial' }}>
      <h2>Weather Application</h2>
      
      <form onSubmit={handleSearch}>
        <input
          type="text"
          value={cityInput}
          onChange={e => setCityInput(e.target.value)}
          placeholder="Введите город..."
        />
        <button type="submit">Search</button>
      </form>

      {loading && <p>Loading...</p>}
      
      {error && <p style={{ color: 'red' }}>Ошибка: {error}</p>}

      {weather && !loading && !error && (
        <div style={{ marginTop: '20px' }}>
          <h3>Погода в г. {weather.city}</h3>
          <p>Temperature: {weather.temp} °C</p>
          <p>Description: {weather.desc}</p>
          <img
            src={`https://openweathermap.org/img/wn/${weather.icon}@2x.png`}
            alt="Weather icon"
          />
        </div>
      )}
    </div>
  );
}

export default App;