import { ThemeProvider, createTheme } from '@mui/material/styles';
import CssBaseline from '@mui/material/CssBaseline';
import VodTable from './pages/vods/vods'
import ClipGrid from './pages/clips/clips'
import Settings from './pages/settings'
import { Layout } from './components/layout'
import { WatchVod } from './pages/vods/watchVod'
import { WatchClip } from './pages/clips/watchClip'
import { Routes, Route } from "react-router";

const darkTheme = createTheme({ palette: { mode: 'dark' }, });

export function App() {
  return (
    <ThemeProvider theme={darkTheme}>
      <CssBaseline />
      <Routes>
        <Route path="/" element={<Layout />} >
          <Route index element={<VodTable />} />
          <Route path="vod/watch" element={ <WatchVod /> } />

          <Route path="clip">
            <Route index element={<ClipGrid />} />
            <Route path="watch" element={ <WatchClip />} />
          </Route>

          <Route path="settings" element={<Settings />} />
        </Route>
      </Routes>
    </ThemeProvider>
  )
}

export default App