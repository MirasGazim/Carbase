import AppBar from '@mui/material/AppBar';
import Toolbar from '@mui/material/Toolbar';
import Typography from '@mui/material/Typography';
import Container from '@mui/material/Container';
import CssBaseline from '@mui/material/CssBaseline';
import Box from '@mui/material/Box';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import Login from './components/Login';

const queryClient = new QueryClient();

function App() {
  return (
    <Box
      sx={{
        minHeight: '100vh',
        backgroundImage: 'url(/bg.jpg)',
        backgroundSize: 'cover',
        backgroundPosition: 'center',
        backgroundAttachment: 'fixed',
      }}
    >
      <Container maxWidth="xl">
        <CssBaseline />
        <AppBar position="sticky" sx={{ backgroundColor: '#0ad4e6' }}>
          <Toolbar>
            <Typography variant="h6">Car Shop</Typography>
          </Toolbar>
        </AppBar>
        <QueryClientProvider client={queryClient}>
          <Box sx={{ mt: 2 }}>
            <Login />
          </Box>
        </QueryClientProvider>
      </Container>
    </Box>
  );
}

export default App;