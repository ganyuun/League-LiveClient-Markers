import Typography from '@mui/material/Typography'
import Paper from '@mui/material/Paper'
import Table from '@mui/material/Table'
import TableBody from '@mui/material/TableBody'
import TableCell from '@mui/material/TableCell'
import TableContainer from '@mui/material/TableContainer'
import TableHead from '@mui/material/TableHead'
import TableRow from '@mui/material/TableRow'
import { DeleteItem } from "../../components/ui/interactFileButton"
import { VodService } from "../../../bindings/LiveClient"
import { useNavigate } from 'react-router-dom'
import Tooltip from '@mui/material/Tooltip';
import IconButton from '@mui/material/IconButton';
import StarBorderIcon from '@mui/icons-material/StarBorder';
import StarIcon from '@mui/icons-material/Star';
import WarningIcon from '@mui/icons-material/Warning';
import React from 'react'
import Avatar from '@mui/material/Avatar';

export default function VodTable() {
  const [vods, setVods] = React.useState<Array<Record<string, any>>>([]);
  const [favs, setFavs] = React.useState<Array<string>>([]);

  React.useEffect(() => {
    VodService.ListVODs().then((data) => { setVods(data as Array<Record<string, any>>) });
  }, [])

  React.useEffect(() => {
    VodService.GetFavorites().then((data) => { setFavs(data as Array<string>) })
  }, []);

  const handleFavorite = async (filename: string) => {
    const newFavs = await VodService.UpdateFavorites(filename)

    if (newFavs) { setFavs(newFavs) }
  }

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

  const navigate = useNavigate();
  function handleNavigate(filename: string) {
    navigate(`./vod/watch?filename=${filename}`, {relative: "route"});
  }

  return (
    <>
      <Typography variant="h4" sx={{fontWeight: 'bold', marginBottom: 2}}>Saved VODs</Typography>

      <Paper sx={{ overflow: 'hidden' }} elevation = {2}>
        <TableContainer sx={{ display: 'flex', justifyContent: 'center', alignItems: 'center' }}>
          <Table>
            <TableHead>
              <TableRow>
                <TableCell>Filename</TableCell>
                <TableCell align="left"></TableCell>
                <TableCell>Champion</TableCell>
                <TableCell>KDA</TableCell>
                <TableCell>Gamemode</TableCell>
                <TableCell>Result</TableCell>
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
                  <TableCell align="right">
                    <IconButton aria-label='Favorite button' 
                      onClick={(e) => {e.stopPropagation(); handleFavorite(vod.Filename)}}
                    >
                      { favs.includes(vod.Filename) ? <StarIcon /> : <StarBorderIcon /> }
                    </IconButton>
                    
                    <DeleteItem filename={vod.Filename} folder="vods" />
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </TableContainer>
      </Paper>
    </>
  );
}