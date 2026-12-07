import axios, { AxiosRequestConfig } from 'axios';
import { CarResponse, Car, CarEntry } from '../types';

const getAuthHeader = (): Record<string, string> => {
  const token = sessionStorage.getItem('jwt');
  if (!token) return {};

  const formattedToken = token.startsWith('Bearer ') ? token : `Bearer ${token}`;
  return { Authorization: formattedToken };
};

const getAxiosConfig = (): AxiosRequestConfig => {
  return {
    headers: {
      ...getAuthHeader(),
      'Content-Type': 'application/json',
    },
  };
};

export const getCars = async (): Promise<CarResponse[]> => {
  const response = await axios.get(
    `${import.meta.env.VITE_API_URL}/api/cars`,
    getAxiosConfig()
  );
  return response.data;
};

export const deleteCar = async (id: number): Promise<void> => {
  await axios.delete(
    `${import.meta.env.VITE_API_URL}/api/cars/${id}`,
    getAxiosConfig()
  );
};

export const addCar = async (car: Car): Promise<CarResponse> => {
  const response = await axios.post(
    `${import.meta.env.VITE_API_URL}/api/cars`,
    car,
    getAxiosConfig()
  );
  return response.data;
};

export const updateCar = async (carEntry: CarEntry): Promise<CarResponse> => {
  const response = await axios.patch(
    `${import.meta.env.VITE_API_URL}/api/cars/${carEntry.id}`,
    carEntry.car,
    getAxiosConfig()
  );
  return response.data;
};