import { useState } from 'react';
import Dialog from '@mui/material/Dialog';
import DialogActions from '@mui/material/DialogActions';
import DialogTitle from '@mui/material/DialogTitle';
import Button from '@mui/material/Button';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { addCar } from '../api/carapi';
import { Car } from '../types';
import CarDialogContent from './CarDialogContent';
import { Fab } from '@mui/material';
import AddIcon from '@mui/icons-material/Add';
import CancelIcon from '@mui/icons-material/Cancel';
import SaveAltIcon from '@mui/icons-material/SaveAlt';

const emptyCar: Car = {
  brand: '',
  model: '',
  color: '',
  registrationNumber: '',
  modelYear: 0,
  price: 0,
};

function AddCar() {
  const [open, setOpen] = useState(false);
  const [car, setCar] = useState<Car>(emptyCar);
  const queryClient = useQueryClient();

  const { mutate } = useMutation(addCar, {
    onSuccess: () => {
      queryClient.invalidateQueries(['cars']);
    },
    onError: (err) => {
      console.error(err);
    },
  });

  const handleClickOpen = () => setOpen(true);
  const handleClose = () => setOpen(false);

  const handleChange = (event: React.ChangeEvent<HTMLInputElement>) => {
    const { name, value } = event.target;
    setCar({
      ...car,
      [name]: name === 'modelYear' || name === 'price' ? Number(value) : value,
    });
  };

  const handleSave = () => {
    mutate(car);
    setCar(emptyCar);
    handleClose();
  };

  return (
    <>
      <Fab color="primary" aria-label="add" onClick={handleClickOpen} sx={{ backgroundColor: '#0ad4e6' }}>
        <AddIcon />
      </Fab>
      <Dialog open={open} onClose={handleClose}>
        <DialogTitle>New car</DialogTitle>
        <CarDialogContent car={car} handleChange={handleChange} />
        <DialogActions>
          <Button variant="outlined" startIcon={<CancelIcon />} onClick={handleClose} sx={{ color: '#0ad4e6' }}>
            Cancel
          </Button>
          <Button variant="outlined" startIcon={<SaveAltIcon />} onClick={handleSave} sx={{ color: '#0ad4e6' }}>
            Save
          </Button>
        </DialogActions>
      </Dialog>
    </>
  );
}

export default AddCar;