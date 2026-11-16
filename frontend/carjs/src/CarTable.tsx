import type { Car } from './types';
import CarRow from './CarRow';

type CarTableProps = {
  cars: Car[];
  onDelete: (id: number) => void;
};

export default function CarTable({ cars, onDelete }: CarTableProps) {
  if (cars.length === 0) {
    return <p>Список машин пуст.</p>;
  }

  return (
    <table className="car-table">
      <thead>
        <tr>
          <th>ID</th>
          <th>Brand</th>
          <th>Model</th>
          <th>Color</th>
          <th>Number</th>
          <th>Year</th>
          <th>Price</th>
          <th>Actions</th>
        </tr>
      </thead>
      <tbody>
        {cars.map((car) => (
          <CarRow key={car.id} car={car} onDelete={onDelete} />
        ))}
      </tbody>
    </table>
  );
}