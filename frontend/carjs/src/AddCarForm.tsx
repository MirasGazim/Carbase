import { useState, useRef } from 'react';
import type { Car } from './types';

type AddCarFormProps = {
  onAddCar: (car: Omit<Car, 'id'>) => void;
};

export default function AddCarForm({ onAddCar }: AddCarFormProps) {
  // 2. Объектный state для формы (как в методичке)
  const [formData, setFormData] = useState({
    brand: '',
    model: '',
    color: '',
    registrationNumber: '',
    modelYear: '',
    price: '',
  });

  // 6. useRef для фокуса на первом инпуте после отправки
  const brandInputRef = useRef<HTMLInputElement>(null);

  // 3. Явный тип React.ChangeEvent для инпута
  const handleChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const { name, value } = e.target;
    setFormData({ ...formData, [name]: value });
  };

  // 3. Явный тип React.FormEvent для сабмита
  const handleSubmit = (e: React.FormEvent<HTMLFormElement>) => {
    e.preventDefault();

    onAddCar({
      brand: formData.brand,
      model: formData.model,
      color: formData.color,
      registrationNumber: formData.registrationNumber,
      modelYear: Number(formData.modelYear) || 0,
      price: Number(formData.price) || 0,
    });

    // Очищаем форму
    setFormData({
      brand: '',
      model: '',
      color: '',
      registrationNumber: '',
      modelYear: '',
      price: '',
    });

    // Возвращаем фокус на первое поле через ref
    brandInputRef.current?.focus();
  };

  return (
    <form onSubmit={handleSubmit} style={{ background: '#f4f4f4', padding: '15px', borderRadius: '8px', marginBottom: '20px' }}>
      <h3>Добавить новый автомобиль</h3>
      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(2, 1fr)', gap: '10px', marginBottom: '10px' }}>
        <input 
          ref={brandInputRef}
          type="text" 
          name="brand"
          placeholder="Brand (например, Toyota)" 
          value={formData.brand} 
          onChange={handleChange} 
          required 
          style={{ padding: '8px' }} 
        />
        <input 
          type="text" 
          name="model"
          placeholder="Model (например, Camry)" 
          value={formData.model} 
          onChange={handleChange} 
          required 
          style={{ padding: '8px' }} 
        />
        <input 
          type="text" 
          name="color"
          placeholder="Color (например, White)" 
          value={formData.color} 
          onChange={handleChange} 
          required 
          style={{ padding: '8px' }} 
        />
        <input 
          type="text" 
          name="registrationNumber"
          placeholder="Registration Number (ABC-123)" 
          value={formData.registrationNumber} 
          onChange={handleChange} 
          required 
          style={{ padding: '8px' }} 
        />
        <input 
          type="number" 
          name="modelYear"
          placeholder="Model Year (например, 2022)" 
          value={formData.modelYear} 
          onChange={handleChange} 
          required 
          style={{ padding: '8px' }} 
        />
        <input 
          type="number" 
          name="price"
          placeholder="Price (например, 25000)" 
          value={formData.price} 
          onChange={handleChange} 
          required 
          style={{ padding: '8px' }} 
        />
      </div>
      <button type="submit" style={{ padding: '10px 20px', background: '#007bff', color: '#fff', border: 'none', borderRadius: '4px', cursor: 'pointer' }}>
        Добавить машину
      </button>
    </form>
  );
}