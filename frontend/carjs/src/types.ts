export type Owner = {
  id: number;
  firstname: string;
  lastname: string;
};

export type Car = {
  id: number;
  brand: string;
  model: string;
  color: string;
  registrationNumber: string;
  modelYear: number;
  price: number;
  ownerId?: number | null;
  owner?: Owner | null;
};