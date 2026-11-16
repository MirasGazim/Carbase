import { useState, useEffect } from 'react';
import type { Car } from './types';
import AddCarForm from './AddCarForm';
import CarTable from './CarTable';
import useTitle from './useTitle'; // Подключаем кастомный хук из лабы

const TOKEN = "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6ImFkbWluIiwicm9sZSI6IkFETUlOIiwic3ViIjoiN2M4NWRiY2UtNTNhOC00OGZiLThmOTUtYzVjMWRkYjJjOWVkIiwiZXhwIjoxNzk0MjkxNDM3fQ.i7s3DJ73Ommm4W2qQbnK6k_uOo7xHEla5jQDbIpoOls";

export default function CarList() {
  const [cars, setCars] = useState<Car[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useTitle(`Автомобилей в базе: ${cars.length}`);
  const fetchCars = async () => {
    try {
      const response = await fetch('http://localhost:8080/api/cars', {
        method: 'GET',
        headers: {
          'Authorization': `Bearer ${TOKEN}`,
          'Content-Type': 'application/json',
        },
      });

      if (!response.ok) {
        throw new Error(`Ошибка HTTP: ${response.status}`);
      }

      const data: Car[] = await response.json();
      setCars(data);
    } catch (err: any) {
      console.error('Не удалось загрузить список машин:', err);
      setError(err.message || 'Ошибка загрузки');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchCars();
  }, []);
  const handleAddCar = async (newCarData: Omit<Car, 'id'>) => {
    try {
      const response = await fetch('http://localhost:8080/api/cars', {
        method: 'POST',
        headers: {
          'Authorization': `Bearer ${TOKEN}`,
          'Content-Type': 'application/json',
        },
        body: JSON.stringify(newCarData),
      });

      if (!response.ok) {
        throw new Error(`Не удалось добавить машину: ${response.status}`);
      }

      fetchCars();
    } catch (err: any) {
      console.error('Ошибка при создании машины:', err);
      alert(err.message);
    }
  };
  const handleDeleteCar = async (id: number) => {
    if (!window.confirm('Вы уверены, что хотите удалить этот автомобиль?')) {
      return;
    }

    try {
      const response = await fetch(`http://localhost:8080/api/cars/${id}`, {
        method: 'DELETE',
        headers: {
          'Authorization': `Bearer ${TOKEN}`,
        },
      });

      if (!response.ok) {
        throw new Error(`Не удалось удалить машину: ${response.status}`);
      }

      fetchCars();
    } catch (err: any) {
      console.error('Ошибка при удалении:', err);
      alert(err.message);
    }
  };

  if (loading) return <div style={{ padding: '20px' }}>Загрузка данных...</div>;
  if (error) return <div style={{ padding: '20px', color: 'red' }}>Ошибка: {error}</div>;

  return (
    <div style={{ padding: '20px', maxWidth: '950px', margin: '0 auto', color: '#f4f2f2' }}>
      <AddCarForm onAddCar={handleAddCar} />

      <CarTable cars={cars} onDelete={handleDeleteCar} />
    </div>
  );
}