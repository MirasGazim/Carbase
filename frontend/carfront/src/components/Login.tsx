import { useState } from 'react';
import axios from 'axios';
import { useQueryClient } from '@tanstack/react-query';
import Box from '@mui/material/Box';
import Card from '@mui/material/Card';
import CardContent from '@mui/material/CardContent';
import Typography from '@mui/material/Typography';
import TextField from '@mui/material/TextField';
import Button from '@mui/material/Button';
import Stack from '@mui/material/Stack';
import Snackbar from '@mui/material/Snackbar';
import Alert from '@mui/material/Alert';
import CircularProgress from '@mui/material/CircularProgress';
import Carlist from './Carlist';

type User = {
  username: string;
  password: string;
};

function Login() {
  const [user, setUser] = useState<User>({ username: '', password: '' });
  const [isAuthenticated, setAuth] = useState(false);
  const [loading, setLoading] = useState(false);
  const [open, setOpen] = useState(false);
  const [isSignUp, setIsSignUp] = useState(false);
  const [snack, setSnack] = useState<{ text: string; severity: 'error' | 'success' }>({
    text: '',
    severity: 'error',
  });
  const queryClient = useQueryClient();

  const handleChange = (event: React.ChangeEvent<HTMLInputElement>) => {
    setUser({ ...user, [event.target.name]: event.target.value });
  };

  const handleLogin = (event?: React.FormEvent) => {
    event?.preventDefault();
    setLoading(true);

    axios
      .post(import.meta.env.VITE_API_URL + '/login', user, {
        headers: { 'Content-Type': 'application/json' },
      })
      .then((res) => {
        const jwtToken = res.headers.authorization;
        if (jwtToken) {
          sessionStorage.setItem('jwt', jwtToken);
          setAuth(true);
        } else {
          setSnack({ text: 'Login failed: Check your username and password', severity: 'error' });
          setOpen(true);
        }
      })
      .catch(() => {
        setSnack({ text: 'Login failed: Check your username and password', severity: 'error' });
        setOpen(true);
      })
      .finally(() => setLoading(false));
  };

  const handleSignUp = (event?: React.FormEvent) => {
  event?.preventDefault();
  setLoading(true);

  axios
    .post(import.meta.env.VITE_API_URL + '/register', user, {
      headers: { 'Content-Type': 'application/json' },
    })
    .then((res) => {
      const jwtToken = res.headers.authorization;
      if (jwtToken) {
        sessionStorage.setItem('jwt', jwtToken);
        setAuth(true);
      } else {
        setSnack({ text: 'Registration failed: no token received', severity: 'error' });
        setOpen(true);
      }
    })
    .catch(() => {
      setSnack({ text: 'Registration failed: username may be taken', severity: 'error' });
      setOpen(true);
    })
    .finally(() => setLoading(false));
    };

  const handleLogout = () => {
    setAuth(false);
    sessionStorage.removeItem('jwt');
    queryClient.clear();
  };

  if (isAuthenticated) {
    return <Carlist logOut={handleLogout} />;
  }

  return (
    <Box
      sx={{
        minHeight: 'calc(100vh - 64px)',
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'center',
        px: 2,
      }}
    >
      <Card
        elevation={4}
        sx={{
          width: '100%',
          maxWidth: 400,
          borderRadius: 3,
        }}
      >
        <CardContent sx={{ p: 4 }}>
          <Stack spacing={3}>
            <Stack spacing={0.5} sx={{ alignItems: 'center' }}>
              <Typography component="h1" variant="h5" sx={{ fontWeight: 600 }}>
                {isSignUp ? 'Sign up' : 'Sign in'}
              </Typography>
              <Typography variant="body2" color="text.secondary">
                {isSignUp
                  ? 'Create an account for Carshop'
                  : 'Enter your credentials to access Carshop'}
              </Typography>
            </Stack>

            <Box component="form" onSubmit={isSignUp ? handleSignUp : handleLogin}>
              <Stack spacing={2}>
                <TextField
                  name="username"
                  label="Username"
                  fullWidth
                  required
                  autoFocus
                  value={user.username}
                  onChange={handleChange}
                />
                <TextField
                  type="password"
                  name="password"
                  label="Password"
                  fullWidth
                  required
                  value={user.password}
                  onChange={handleChange}
                />
                <Button
                  type="submit"
                  variant="contained"
                  color="primary"
                  size="large"
                  fullWidth
                  disabled={loading}
                  sx={{ mt: 1, py: 1.2, fontWeight: 600 }}
                >
                  {loading ? (
                    <CircularProgress size={24} color="inherit" />
                  ) : isSignUp ? (
                    'Sign up'
                  ) : (
                    'Login'
                  )}
                </Button>
                <Button
                  fullWidth
                  onClick={() => setIsSignUp(!isSignUp)}
                  disabled={loading}
                >
                  {isSignUp
                    ? 'Already have an account? Sign in'
                    : "Don't have an account? Sign up"}
                </Button>
              </Stack>
            </Box>
          </Stack>
        </CardContent>
      </Card>

      <Snackbar
        open={open}
        autoHideDuration={3000}
        onClose={() => setOpen(false)}
        anchorOrigin={{ vertical: 'bottom', horizontal: 'center' }}
      >
        <Alert
          onClose={() => setOpen(false)}
          severity={snack.severity}
          variant="filled"
          sx={{ width: '100%' }}
        >
          {snack.text}
        </Alert>
      </Snackbar>
    </Box>
  );
}

export default Login;