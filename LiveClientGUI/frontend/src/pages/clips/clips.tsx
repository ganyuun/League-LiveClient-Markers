import Typography from '@mui/material/Typography'
import Box from '@mui/material/Box'
import Card from '@mui/material/Card'
import CardContent from '@mui/material/CardContent'
import CardMedia from '@mui/material/CardMedia'
import CardActionArea from '@mui/material/CardActionArea'
import CardActions from '@mui/material/CardActions'
import Chip from '@mui/material/Chip';
import Tab from '@mui/material/Tab';
import Tabs from '@mui/material/Tabs';
import IconButton from '@mui/material/IconButton';
import Button from '@mui/material/Button';
import EditIcon from '@mui/icons-material/Edit';
import Dialog from '@mui/material/Dialog';
import TextField from '@mui/material/TextField';
import DialogActions from '@mui/material/DialogActions';
import DialogContent from '@mui/material/DialogContent';
import DialogContentText from '@mui/material/DialogContentText';
import DialogTitle from '@mui/material/DialogTitle';
import Skeleton from '@mui/material/Skeleton';
import { TransitionGroup } from 'react-transition-group';
import Fade from '@mui/material/Fade';
import { TrashItem, RestoreItem, FavoriteItem, DeleteItem, RevealItem } from "../../components/ui/interactFileButton"
import { ClipService, FileService } from "../../../bindings/LiveClient"
import { useNavigate } from "react-router";
import { Events } from '@wailsio/runtime'
import '@videojs/react/video/skin.css';
import React from 'react'
import Tooltip from '@mui/material/Tooltip'

export default function ClipsTab() {
    const [currentTab, setCurrentTab] = React.useState(0);

    const handleTabChange = (e: React.SyntheticEvent, newValue: number) => {
        setCurrentTab(newValue)
    }

    return (
        <>
            <Typography variant="h4" sx={{ fontWeight: 'bold', marginBottom: 2 }}>Clips</Typography>
            
            <Tabs value={currentTab} onChange={handleTabChange} sx={{ justifySelf: "center", marginBottom: 2 }}>
                <Tab label="Active" />
                <Tab label="Favorited" />
                <Tab label="Trash" />
            </Tabs>

            <div>
                {currentTab === 0 ? <ActiveClips filter="Active" /> : null }
                {currentTab === 1 ? <ActiveClips filter="Favorited" /> : null }
                {currentTab === 2 ? <TrashedClips /> : null }
            </div>
        </>
    )
}

function EditButton({filename, alias}) {
    const [dialogOpen, setDialogOpen] = React.useState<boolean>(false);
    const handleDialogClose = (e?: Event) => { setDialogOpen(false); }

    const [renameTarget, setRenameTarget] = React.useState<Record<string, string>>({Filename: "", Alias: ""});

    const handleEditButtonClick = (filename: string, alias: string) => {
        setRenameTarget({Filename: filename, Alias: alias}); 
        setDialogOpen(true);
    }

    return (
        <>
            <IconButton onClick={ () => { handleEditButtonClick(filename, alias) } }>
                <EditIcon />
            </IconButton>

            <RenameClipDialog dialogOpen={dialogOpen} handleClose={handleDialogClose} renameTarget={renameTarget} />
        </>
    )
}

// used for either all / favorited clips
export function ActiveClips({filter}) {
    const [clips, setClips] = React.useState<Array<Record<string, any>> | null>(null);

    const loadClips = async () => {
        const clipList = await ClipService.ListClips(filter) as Array<Record<string, any>>
        setClips(clipList);
    }

    React.useEffect(() => { loadClips() }, []);

    Events.On("FileFavorite", () => { loadClips(); });
    Events.On("FileTrash", () => { loadClips(); });
    Events.On("FileRename", () => { loadClips(); });

    const navigate = useNavigate();

    function handleNavigate(filename: string) { 
        navigate(`./watch?filename=${filename}`, {relative: "route"});
    }

    const skeleton = new Array(3);

    if (!clips) {
        return (
            <Box sx={{ display: 'flex', gap: 1, flexGrow: 1, flexWrap: 'wrap', alignItems: "center" }}>
                { skeleton.map(() => ( <Skeleton variant="rounded" height={302} width={322} /> )) }
            </Box>
        )
    }

    if (clips && clips.length === 0) {
        return (
            <Fade in={true}>
                <Typography variant="h4" sx={{ justifySelf: "center", fontWeight: "bold" }}>No clips found!</Typography>
            </Fade>
        )
    }

    if (clips) {
        return (
            <TransitionGroup sx={{ display: 'flex', gap: 1, flexGrow: 1, flexWrap: 'wrap', alignItems: "center" }} component={Box}>
                {
                    clips.map((clip) => (
                        <Fade key={clip.Filename}>
                            <Card variant='outlined' sx={{ borderRadius: 3 }}>
                                <CardActionArea onClick={() => handleNavigate(clip.Filename)}>
                                    <CardMedia component='img' image={clip.Thumbnail} height='180' />
                                    <CardContent>
                                        <Typography variant='h6' sx={{ fontWeight: 'bold' }}>{ clip.Alias != "" ? clip.Alias : clip.Filename }</Typography>
                                        { clip.Alias != "" ? 
                                            <Typography variant="caption">({clip.Filename})</Typography>
                                            : ""
                                        }
                                    </CardContent>
                                </CardActionArea>

                                <CardActions sx={{ display: "flex", justifyContent: "space-between" }}>
                                    <Box sx={{ alignSelf: "flex-end" }}>
                                        <Chip label={clip.Duration} />
                                    </Box>
                                    
                                    <Box sx={{ display: "flex", flexDirection: "row", alignItems: "flex-end" }}>
                                        <FavoriteItem folder="clips" filename={clip.Filename} />
                                        <EditButton filename={clip.Filename} alias={clip.Alias} />
                                        <RevealItem folder="clips" filename={clip.Filename} />
                                        <TrashItem table="clips" filename={clip.Filename} />
                                    </Box>
                                </CardActions>
                            </Card>
                        </Fade>
                    )
                )}
            </TransitionGroup>
        )
    }
}

export function TrashedClips() {
    const [clips, setClips] = React.useState<Array<Record<string, any>>>([]);

    const loadClips = async () => {
        const clipList = await ClipService.ListClips("Trash") as Array<Record<string, any>>
        setClips(clipList);
    }

    React.useEffect(() => {
        loadClips()
    }, []);

    Events.On("FileRestore", () => { loadClips(); });
    Events.On("FileDelete", () => { loadClips(); });
    Events.On("FileRename", () => { loadClips(); });

    const navigate = useNavigate();

    function handleNavigate(filename: string) { 
        navigate(`./watch?filename=${filename}`, {relative: "route"});
    }

    const skeleton = new Array(3);

    if (!clips) {
        return (
            <Box sx={{ display: 'flex', gap: 1, flexGrow: 1, flexWrap: 'wrap', alignItems: "center" }}>
                { skeleton.map(() => ( <Skeleton variant="rounded" height={302} width={322} /> )) }
            </Box>
        )
    }

    if (clips && clips.length === 0) {
        return (
            <Fade in={true}>
                <Typography variant="h4" sx={{ justifySelf: "center", fontWeight: "bold" }}>No clips found!</Typography>
            </Fade>
        )
    }

    return (
        <TransitionGroup sx={{ display: 'flex', gap: 1, flexGrow: 1, flexWrap: 'wrap', alignItems: "center" }} component={Box}>
            {clips.map((clip) => (
                <Fade key={clip.Filename}>
                    <Card variant='outlined' sx={{ borderRadius: 3 }} key={clip.Filename}>
                        <CardActionArea onClick={() => handleNavigate(clip.Filename)}>
                            <CardMedia component='img' image={clip.Thumbnail} height='180' />
                            <CardContent>
                                <Typography variant='h6' sx={{ fontWeight: 'bold' }}>{ clip.Alias != "" ? clip.Alias : clip.Filename }</Typography>
                                { clip.Alias != "" ? 
                                    <Typography variant="caption">({clip.Filename})</Typography>
                                    : ""
                                }
                            </CardContent>
                        </CardActionArea>

                        <CardActions sx={{ display: "flex", justifyContent: "space-between" }}>
                            <Box sx={{ alignSelf: "flex-end" }}>
                                <Tooltip 
                                    title={`This clip will be deleted on ${clip.Expires}`}
                                    placement='top'
                                >
                                    <Chip label={clip.Expires} />
                                </Tooltip>
                                
                            </Box>
                            
                            <Box sx={{ display: "flex", flexDirection: "row", alignItems: "flex-end" }}>
                                <RestoreItem table="clips" filename={clip.Filename} />
                                <RevealItem folder="clips" filename={clip.Filename} />
                                <DeleteItem folder="clips" filename={clip.Filename} />
                            </Box>
                        </CardActions>
                    </Card>
                </Fade>
                
            ))}
        </TransitionGroup>
    )
}

export function RenameClipDialog({dialogOpen, handleClose, renameTarget}) {
    const [textInput, setTextInput] = React.useState<string>("");

    React.useEffect(() => {
        setTextInput(renameTarget.Alias.length > 0 ? renameTarget.Alias : "");
    }, [renameTarget]);

    const renameInputValidation = () => {
        if (renameTarget.Alias == textInput) { return true; }
        if (textInput.length >= 45) { return true; }
        return false;
    }

    const handleSubmission = (e) => {
        e.preventDefault();
        FileService.RenameFile("clips", renameTarget.Filename, textInput);
        handleClose();
    }
    
    return (
        <Dialog open={dialogOpen} onClose={handleClose}>
            <DialogTitle>Rename { renameTarget.Alias.length > 0 ? renameTarget.Alias : renameTarget.Filename }?</DialogTitle>
            <DialogContent sx={{ display: 'flex', flexDirection: "column", justifyItems: "center" }}>
                <DialogContentText>Would you like to rename { renameTarget.Alias.length > 0 ? renameTarget.Alias : renameTarget.Filename }?</DialogContentText>
                <form onSubmit={ handleSubmission }>
                    <TextField 
                        label="New name"
                        value={textInput}
                        onChange={(e: React.ChangeEvent<HTMLInputElement>) => { setTextInput(e.target.value) } }
                        variant="outlined" 
                        autoFocus
                        sx={{ marginTop: 2, width: "100%" }} 
                    />
                </form>
                
            </DialogContent>
            <DialogActions>
                <Button disabled={renameInputValidation()} >Yes</Button>
                <Button onClick={ handleClose }>No</Button>
            </DialogActions>
        </Dialog>
    )
}