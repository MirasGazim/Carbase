import React from 'react';
import type { Car } from './types';

type CarRowProps = {
  car: Car;
  onDelete: (id: number) => void;
};
function CarRow({ car, onDelete }: CarRowProps) {
  return (
    <tr>
      <td>{car.id}</td>
      <td>{car.brand}</td>
      <td>{car.model}</td>
      <td>{car.color}</td>
      <td>{car.registrationNumber}</td>
      <td>{car.modelYear}</td>
      <td>{car.price}</td>
      <td>
        <button 
          onClick={() => onDelete(car.id!)}
          className="delete-btn"
        >
          Удалить
        </button>
      </td>
    </tr>
  );
}
export default React.memo(CarRow);