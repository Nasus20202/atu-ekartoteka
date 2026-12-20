import '@fontsource-variable/geist/index.css';
import './styles.css';

import { RouterProvider } from '@tanstack/react-router';
import { createRoot } from 'react-dom/client';

import { router } from './router';

const root = document.getElementById('root');
if (root) createRoot(root).render(<RouterProvider router={router} />);
