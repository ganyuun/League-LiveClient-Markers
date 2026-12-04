import Typography from '@mui/material/Typography'
import Box from '@mui/material/Box'
import Card from '@mui/material/Card'
import CardContent from '@mui/material/CardContent'
import CardMedia from '@mui/material/CardMedia'
import CardActionArea from '@mui/material/CardActionArea'
import CardActions from '@mui/material/CardActions'
import Chip from '@mui/material/Chip';
import { DeleteItem, RevealItem } from "../../components/ui/interactFileButton"
import { ClipService } from "../../../bindings/LiveClient"
import { useNavigate } from "react-router";
import '@videojs/react/video/skin.css';
import React from 'react'

export default function ClipGrid() {
    const [clips, setClips] = React.useState<Array<Record<string, any>>>([]);

    React.useEffect(() => {
        ClipService.ListClips().then((data) => { setClips(data as Array<Record<string, any>>) })
    }, []);

    const navigate = useNavigate();
    function handleNavigate(filename: string) { navigate(`./watch?filename=${filename}`, {relative: "route"}); }

    return (
        <>
            <Typography variant="h4" sx={{ fontWeight: 'bold', marginBottom: 2 }}>Clips</Typography>
            <Box sx={{ display: 'flex', gap: 1, flexGrow: 1, flexWrap: 'wrap' }}>
                {clips.map((clip) => (
                    <Card variant='outlined' sx={{ height: 300 }} key={clip.Filename}>
                        <CardActionArea onClick={() => handleNavigate(clip.Filename)}>
                            <CardMedia component='img' image={clip.Thumbnail} height='180' />
                            <CardContent>
                                <Typography variant='h6' sx={{ fontWeight: 'bold' }}>{ clip.Alias.length > 0 ? clip.Alias : clip.Filename }</Typography>
                            </CardContent>
                        </CardActionArea>

                        <CardActions sx={{ display: "flex", justifyContent: "space-between" }}>
                            <Box>
                                <Chip label={clip.Duration} />
                            </Box>
                            
                            <Box>
                                <DeleteItem folder="clips" filename={clip.Filename} />
                                <RevealItem folder="clips" filename={clip.Filename} />
                            </Box>
                        </CardActions>
                    </Card>
                ))}
            </Box>
        </>
    )
}