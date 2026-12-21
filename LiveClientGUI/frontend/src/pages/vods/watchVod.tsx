import Typography from '@mui/material/Typography'
import Box from '@mui/material/Box'
import Paper from '@mui/material/Paper'
import Table from '@mui/material/Table'
import TableBody from '@mui/material/TableBody'
import TableCell from '@mui/material/TableCell'
import TableHead from '@mui/material/TableHead'
import TableRow from '@mui/material/TableRow'
import TablePagination from '@mui/material/TablePagination';
import Tooltip from '@mui/material/Tooltip'
import IconButton from '@mui/material/IconButton';
import LaunchIcon from '@mui/icons-material/Launch';
import type { Theme } from '@mui/material/styles';
import { useTheme } from '@mui/material/styles';
import FormControl from '@mui/material/FormControl';
import OutlinedInput from '@mui/material/OutlinedInput';
import InputLabel from '@mui/material/InputLabel';
import Select from '@mui/material/Select';
import MenuItem from '@mui/material/MenuItem';
import type { SelectChangeEvent } from '@mui/material/Select';
import Chip from '@mui/material/Chip';
import { CSSProperties } from "@mui/material/styles";
import { Video, VideoSkin } from "@videojs/react/video";
import { 
    createPlayer, timeFeature, volumeFeature, 
    playbackFeature, selectTime, usePlayer, 
    controlsFeature, pipFeature, fullscreenFeature, 
    selectPlayback } from '@videojs/react'
import { useSearchParams } from "react-router-dom";
import { MediaService, VodService } from '../../../bindings/LiveClient'
import React from "react";
import { ClipVod } from '../../components/clipVod'

const { Player } = createPlayer({
    features: [volumeFeature, timeFeature, playbackFeature, controlsFeature, pipFeature, fullscreenFeature]
});

function SeekVod({ seconds }: { seconds: number }) {
    const seeker = usePlayer(selectTime);
    const player = usePlayer(selectPlayback);
    
    const handleSeek = async () => {
        if (!seeker || !player) { return; }
        
        const position = await seeker?.seek(seconds - 1);
        player.play();
        console.log(`Seeked to ${position} successfully!`);
    };

    return (
        <Tooltip title="Jump to event">
            <IconButton onClick={handleSeek} disabled={!seeker}>
                <LaunchIcon />
            </IconButton>
        </Tooltip>
    )
}

const ITEM_HEIGHT = 48;
const ITEM_PADDING_TOP = 8;

function getStyles(name: string, personName: string[], theme: Theme) {
    return {
        fontWeight: personName.includes(name)
            ? theme.typography.fontWeightMedium
            : theme.typography.fontWeightRegular,
    };
}

export function WatchVod() {
    const [searchParams] = useSearchParams();
    const filename = searchParams.get('filename');
    const [src, setSrc] = React.useState<string>("");

    React.useEffect(() => {
        if (filename) { MediaService.GetVodURL(filename).then((url) => setSrc(url)); }
    }, [filename]);

    const theme = useTheme();
    const allFilters = ['ChampionKill', 'Multikill', 'Assist', 'Death', 'Ace', 'Custom'];
    const [eventFilter, setEventFilter] = React.useState<Array<string>>(["ChampionKill", "Assist", "Death", "Custom"]);

    const handleFilterChange = (event: SelectChangeEvent<typeof eventFilter>) => {
        const {target: {value},} = event
        setEventFilter( typeof value === 'string' ? value.split(',') : value, );
    };

    const [events, setEvents] = React.useState<Array<Record<string, any>>>([]);

    if (filename) {
        React.useEffect(() => {
            VodService.ListEvents(filename).then((events) => { setEvents(events as Array<Record<string, any>>) });
        }, []);
    }

    const [page, setPage] = React.useState(0);
    const [rowsPerPage, setRowsPerPage] = React.useState(5);
    const handleChangePage = (event: unknown, newPage: number) => { setPage(newPage); };
    const handleChangeRowsPerPage = (event: React.ChangeEvent<HTMLInputElement>) => {
        setRowsPerPage(+event.target.value);
        setPage(0);
    };
    const emptyRows = page > 0 ? Math.max(0, (1 + page) * rowsPerPage - events.filter((event) => eventFilter.includes(event.EventName)).length) : 0;

    if (!src) return (
        <>
            <Typography variant="h5" sx={{ fontWeight: 'bold', marginBottom: 2 }}>{filename}</Typography>
            <Typography variant="body1">Loading...</Typography>
        </>
    )

    function formatTime(seconds: number) {
        const min = Math.floor(seconds / 60).toString()
        const sec = (seconds % 60).toFixed(2).toString()
        return `${min.padStart(2, "0")}:${sec.padStart(5, "0")}`
    }

    if (src && events.length > 0) {
        return (
            <>
                <Typography variant="h5" sx={{ fontWeight: 'bold', marginBottom: 2 }}>{filename}</Typography>

                <Box sx={{ display: "flex", flexWrap: "wrap", justifyContent: "center", gap: 3, marginBottom: 3 }}>
                    <Player>
                        <VideoSkin style={{ 
                            flex: "3 2.5 70%", 
                            maxHeight: "75vh",
                            '--media-controls-before-start': 'visible', aspectRatio: '16/9' } as CSSProperties}
                        >
                            <Video key={filename} src={src} id="vodPlayer" preload="metadata" playsInline />
                        </VideoSkin>
                        
                        <Box sx={{ flexDirection: "column" }}>
                            <FormControl sx={{ width: 381, marginBottom: 2 }}>
                                <InputLabel id="filterLabel">Filter Events</InputLabel>
                                <Select
                                    labelId='filterLabel'
                                    id="eventFilterSelect"
                                    multiple
                                    value={eventFilter}
                                    renderValue={(selected) => (
                                        <Box sx={{ display: "flex", flexWrap: "wrap", gap: 0.5 }}>
                                            {selected.map((value) => (
                                                <Chip key={value} label={value} size="small" />
                                            ))}
                                        </Box>
                                    )}
                                    onChange={handleFilterChange}
                                    input={ <OutlinedInput label="Filter Events" /> }
                                    MenuProps={
                                        { 
                                            slotProps: { 
                                                paper: { 
                                                    style: {
                                                        maxHeight: ITEM_HEIGHT * 4.5 + ITEM_PADDING_TOP, width: 250, },
                                                    }, 
                                            }, 
                                        }
                                    }
                                >
                                    {allFilters.map((filter) => (
                                        <MenuItem
                                            key={filter}
                                            value={filter}
                                            style={getStyles(filter, eventFilter, theme)}
                                        >
                                            {filter}
                                        </MenuItem>
                                    ))}
                                </Select>
                            </FormControl>

                            <Paper sx={{ width: "fit-content", height: "fit-content", flex: "0.2 0.2 content" }} elevation = {2}>
                                <Table sx={{ width: '100%', height: '100%' }} size="small">
                                    <TableHead>
                                        <TableRow>
                                            <TableCell>Event</TableCell>
                                            <TableCell>Time</TableCell>
                                            <TableCell align="right">Seek</TableCell>
                                        </TableRow>
                                    </TableHead>
                                    <TableBody>
                                        {
                                            events
                                                .filter((event) => eventFilter.includes(event.EventName))
                                                .slice(page * rowsPerPage, page * rowsPerPage + rowsPerPage)
                                                .map((event) => (
                                                    <TableRow key={event.Row} >
                                                        <TableCell>{ event.EventName }</TableCell>
                                                        <TableCell>{ formatTime(event.EventTime) }</TableCell>
                                                        <TableCell align="right"> <SeekVod seconds={event.EventTime} /> </TableCell>
                                                    </TableRow>
                                                ))
                                                
                                        }
                                        { emptyRows > 0 && ( <TableRow style={{ height: 53 * emptyRows }} /> )}
                                    </TableBody>
                                </Table>
                                <TablePagination 
                                    component="div"
                                    count={events.filter((event) => eventFilter.includes(event.EventName)).length}
                                    rowsPerPageOptions={[5, 10, 15]}
                                    page={page}
                                    onPageChange={handleChangePage}
                                    rowsPerPage={rowsPerPage}
                                    onRowsPerPageChange={handleChangeRowsPerPage}
                                    sx={{ width: 'fit-content' }}
                                />
                            </Paper>
                        </Box>
                        
                        <Box sx={{ width: "100%", flexShrink: 0 }}>
                            <ClipVod filename={filename} />
                        </Box>
                    </Player>
                </Box>
            </>
        )
    }

    return (
        <>
            <Typography variant="h5" sx={{ fontWeight: 'bold', marginBottom: 2 }}>{filename}</Typography>

            <Box sx={{ width: '100%', height: '100%' }}>
                <Player>
                    <VideoSkin style={{ width: '100%', height: '90%', aspectRatio: '16 / 9', '--media-controls-before-start': 'visible', flexGrow: 2 } as CSSProperties}>
                        <Video key={filename} src={src} preload="metadata" playsInline  />
                    </VideoSkin>

                    <Typography variant="h6" sx={{ fontWeight: 'bold', color: 'crimson', justifySelf: 'center', my: 2 }}>No events found for this VOD!</Typography>

                    <ClipVod filename={filename} />
                </Player>
            </Box>
        </>
    )
}