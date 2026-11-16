import CarList from './CarList';
import './App.css';

function App() {
  return (
    <div style={{ minHeight: '100vh', background: '#f9f9f9' }}>
      <header style={{ padding: '10px 20px', background: '#333', color: '#fff' }}>
        <h1>Панель управления автомобилями</h1>
      </header>
      <main>
        <CarList />
      </main>
    </div>
  );
}

export default App;