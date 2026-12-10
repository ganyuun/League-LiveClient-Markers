import Typography from '@mui/material/Typography'
import Tab from '@mui/material/Tab';
import Tabs from '@mui/material/Tabs';
import Paper from '@mui/material/Paper'
import Skeleton from '@mui/material/Skeleton';
import Table from '@mui/material/Table'
import TableBody from '@mui/material/TableBody'
import TableCell from '@mui/material/TableCell'
import TableContainer from '@mui/material/TableContainer'
import TableHead from '@mui/material/TableHead'
import TableRow from '@mui/material/TableRow'
import Fade from '@mui/material/Fade';
import { TransitionGroup } from 'react-transition-group';
import { TrashItem, RestoreItem, DeleteItem, FavoriteItem } from "../../components/ui/interactFileButton"
import { VodService } from "../../../bindings/LiveClient"
import { useNavigate } from 'react-router-dom'
import { Events } from '@wailsio/runtime'
import React from 'react'
import Avatar from '@mui/material/Avatar';

export default function VodTable() {
  const [currentTab, setCurrentTab] = React.useState(0);

  const handleTabChange = (e: React.SyntheticEvent, newValue: number) => { 
    setCurrentTab(newValue);
  }

  return (
    <>
      <Typography variant="h4" sx={{fontWeight: 'bold', marginBottom: 2}}>Saved VODs</Typography>

      <Tabs value={currentTab} onChange={handleTabChange} sx={{ justifySelf: "center", marginBottom: 2 }}>
        <Tab label="Active" />
        <Tab label="Favorited" />
        <Tab label="Trash" />
      </Tabs>

      <div>
          {currentTab === 0 ? <DisplayVods filter="Active" /> : null }
          {currentTab === 1 ? <DisplayVods filter="Favorited" /> : null }
          {currentTab === 2 ? <DisplayVods filter="Trash" /> : null }
      </div>
    </>
  )
}

export function DisplayVods({filter}) {
  const [vods, setVods] = React.useState<Array<Record<string, any>> | null>(null);

  const loadVods = async () => {
    const vodList = await VodService.ListVODs(filter) as Array<Record<string, any>>
    setVods(vodList);
  }

  React.useEffect(() => {
    loadVods();
  }, [filter])

  function formatVodCell(value: string) {
    if (!value) return "-";
    else {
      if (value === 'Win') {
        return <Typography variant='body1' sx={{color: 'forestGreen', fontWeight: 'bold'}}>{value}</Typography>
      } else if (value === 'Loss') {
        return <Typography variant='body1' sx={{color: 'crimson', fontWeight: 'bold'}}>{value}</Typography>
      }

      return value;
    }
  }

  function formatImgCell(value: string) {
    if (!value) return "No events data";
    return <Avatar src={value} variant="square" sx={{ width: 35 }} />
  }

  Events.On("FileFavorite", () => { loadVods(); });
  Events.On("FileTrash", () => { loadVods(); });
  Events.On("FileRestore", () => { loadVods(); });
  Events.On("FileDelete", () => { loadVods(); });

  const navigate = useNavigate();

  function handleNavigate(filename: string) {
    navigate(`./vod/watch?filename=${filename}`, {relative: "route"});
  }

  if (!vods) {
    return (
      <Skeleton variant="rounded" sx={{ height: "100%", width: "100%" }} />
    )
  }

  if (vods && vods.length === 0) {
    return (
      <Fade in={true}>
        <Typography variant="h5" sx={{ justifySelf: "center", fontWeight: "bold" }}>No VODs found!</Typography>
      </Fade>
    )
  }

  if (vods) {
    return (
      <Paper sx={{ overflow: 'hidden' }} elevation = {2}>
        <TableContainer sx={{ justifyContent: 'center', alignItems: 'center' }}>
          <Fade in={true}>
            <Table>
              <TableHead>
                <TableRow>
                  <TableCell>Filename</TableCell>
                  <TableCell align="left"></TableCell>
                  <TableCell>Champion</TableCell>
                  <TableCell>KDA</TableCell>
                  <TableCell>Gamemode</TableCell>
                  <TableCell>Result</TableCell>
                  { filter == "Trash" ? <TableCell>Expiring</TableCell> : null }
                  <TableCell align="right">Actions</TableCell>
                </TableRow>
              </TableHead>
              <TableBody>
                {vods.map((vod) => (
                  <TableRow key={vod.Filename} hover onClick={ () => handleNavigate(vod.Filename) } sx={{ cursor: 'pointer' }}>
                    <TableCell>{vod.Filename}</TableCell>
                    <TableCell align="left">{ formatImgCell(vod.Icon) }</TableCell>
                    <TableCell>{ formatVodCell(vod.Champion) }</TableCell>
                    <TableCell>{ formatVodCell(vod.KDA) }</TableCell>
                    <TableCell>{ formatVodCell(vod.Gamemode) }</TableCell>
                    <TableCell>{ formatVodCell(vod.Result) }</TableCell>
                    { 
                      filter == "Trash" ? 
                      <>
                        <TableCell>{vod.Expiring}</TableCell> 
                        <TableCell align="right">
                          <RestoreItem table="videos" filename={vod.Filename} />
                          <DeleteItem folder="vods" filename={vod.Filename} />
                        </TableCell>
                      </>
                      : 
                      <TableCell align="right">
                        <FavoriteItem folder="vods" filename={vod.Filename} />
                        <TrashItem table="videos" filename={vod.Filename} />
                      </TableCell> 
                    }
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </Fade>
        </TableContainer>
      </Paper>
    )
  }
}