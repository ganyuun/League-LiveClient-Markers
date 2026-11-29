import Accordion from "@mui/material/Accordion";
import AccordionSummary from "@mui/material/AccordionSummary";
import AccordionDetails from "@mui/material/AccordionDetails";
import Typography from "@mui/material/Typography";
import Box from "@mui/material/Box";
import Slider from "@mui/material/Slider";
import Button from "@mui/material/Button"
import Alert from "@mui/material/Alert";
import Dialog from "@mui/material/Dialog"
import DialogTitle from "@mui/material/DialogTitle"
import DialogContent from "@mui/material/DialogContent"
import DialogActions from "@mui/material/DialogActions"
import Collapse from '@mui/material/Collapse';
import React from "react";
import { VodService, FileService } from "../../bindings/LiveClient"
import { Events } from '@wailsio/runtime'
import { Link } from "react-router-dom"
import { selectPlayback, selectTime, usePlayer } from "@videojs/react";

export function ClipVod({ filename }) {
    const [sliderValue, setSliderValue] = React.useState<number[]>([1, 30])
    const minDistance = 2;

    const seeker = usePlayer(selectTime);
    const player = usePlayer(selectPlayback);
    
    const handleSliderChange = async (event: Event, newValue: number[], activeThumb: number) => {
        if (activeThumb === 0) {
            setSliderValue([ Math.min(newValue[0], sliderValue[1] - minDistance), sliderValue[1] ]);
        } else {
            setSliderValue([ sliderValue[0], Math.max(newValue[1], sliderValue[0] + minDistance) ]);
        }

        if (seeker && player) {
            await seeker?.seek(sliderValue[0])
            player.play();
        }
    }

    const [vodDuration, setVodDuration] = React.useState(0.0)
    
    React.useEffect(() => {
        VodService.GetVodLength(filename).then((duration) => { setVodDuration(duration as number) });
    });

    function formatTime(seconds: number, decimal: boolean) {
        const min = Math.floor(seconds / 60).toString().padStart(2, "0")

        if (decimal) {
            const sec = (seconds % 60).toFixed(2).toString()
            return `${min}:${sec.padStart(5, "0")}`
        } else {
            const sec = (seconds % 60).toFixed(0).toString()
            return `${min}:${sec.padStart(2, "0")}`
        }
    }

    const [alertOpen, setAlertOpen] = React.useState(false);
    const [progressValue, setProgressValue] = React.useState<number>(0);
    Events.On("clipProgress", (event) => { setProgressValue(Number(event.data.Progress)) });

    const [clipName, setClipName] = React.useState<string>("");
    const [dialogOpen, setDialogOpen] = React.useState(false);
    const handleDialogClose = () => { setDialogOpen(false); }
    Events.Once("ClipComplete", (event) => { 
        setDialogOpen(true); 
        setClipName(event.data.ClipName)
    });

    return (
        <Accordion>
            <AccordionSummary>
                <Typography variant="h5" sx={{ fontWeight: "bold" }}>Clip VOD!</Typography>
            </AccordionSummary>
            <AccordionDetails>
                <Box sx={{ width: '100%' }}>
                    <Slider
                        value={sliderValue}
                        min={0}
                        max={vodDuration}
                        onChange={handleSliderChange}
                        valueLabelDisplay="auto"
                        valueLabelFormat={(value) => formatTime(value, false)}
                        disableSwap
                    />

                    <Box sx={{ display: 'flex', justifyContent: 'space-between' }}>
                        <Typography variant="subtitle1">0:00</Typography>
                        <Typography variant="subtitle1">{formatTime(vodDuration, true)}</Typography>
                    </Box>
                </Box>

                <Button 
                    variant="contained" 
                    onClick={ () => { setAlertOpen(true); VodService.ClipVod(filename, sliderValue)} }
                    sx={{ marginTop: 2 }}
                >
                    Clip!
                </Button>
                
                <Collapse in={alertOpen}>
                    <Alert 
                        severity="info"
                        sx={{ marginTop: 3 }} 
                        onClose={() => setAlertOpen(false)}
                    >
                        Clipping VOD... {progressValue}%
                    </Alert>
                </Collapse>

                <Dialog
                    open={dialogOpen}
                    onClose={handleDialogClose}
                    role="alertdialog"
                >
                    <DialogTitle>Open new clip now?</DialogTitle>
                    <DialogContent>Clip created successfully! Would you like to watch it now?</DialogContent>
                    <DialogActions>
                        <Link to={`../clip/watch?filename=${clipName}`}> <Button onClick={ handleDialogClose } >Yes</Button> </Link>
                        <Button onClick={ () => handleDialogClose } >No</Button>
                        <Button onClick={ () => { handleDialogClose; FileService.RevealFile("clips", clipName) } } >Open in File Explorer</Button>
                    </DialogActions>
                </Dialog>
            </AccordionDetails>
        </Accordion>
    )
}