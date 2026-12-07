export type CarResponse = {
  id: number;
  brand: string;
  model: string;
  color: string;
  registrationNumber: string;
  modelYear: number;
  price: number;
};

export type Car = Omit<CarResponse, 'id'>;

export type CarEntry = {
  car: Car;
  id: number;
};