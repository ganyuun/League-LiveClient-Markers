import Button from '@mui/material/Button'
import IconButton from '@mui/material/IconButton';
import Tooltip from '@mui/material/Tooltip';
import DeleteIcon from '@mui/icons-material/Delete';
import RestoreIcon from '@mui/icons-material/Restore';
import DeleteForeverIcon from '@mui/icons-material/DeleteForever';
import FolderOpenIcon from '@mui/icons-material/FolderOpen';
import StarBorderIcon from '@mui/icons-material/StarBorder';
import StarIcon from '@mui/icons-material/Star';
import Dialog from '@mui/material/Dialog';
import DialogTitle from '@mui/material/DialogTitle';
import DialogContent from '@mui/material/DialogContent';
import DialogContentText from '@mui/material/DialogContentText';
import DialogActions from '@mui/material/DialogActions';
import { FileService } from "../../../bindings/LiveClient"
import { useLocation, useNavigate } from 'react-router'
import React from "react"

export function FavoriteItem({folder, filename}) {
    const [favorites, setFavs] = React.useState<Array<string>>([]);

    React.useEffect(() => {
        FileService.GetFavorites(folder).then((data) => { setFavs(data as Array<string>) })
    }, []);

    const handleFavorite = async () => {
        const newFavs = await FileService.UpdateFavorites(folder, filename)
        if (newFavs) { setFavs(newFavs) }
    }

    return (
        <Tooltip title="Favorite">
            <IconButton aria-label='Favorite button' 
                onClick={(e) => { e.stopPropagation(); handleFavorite() }}
            >
                { favorites.includes(filename) ? <StarIcon /> : <StarBorderIcon /> }
            </IconButton>
        </Tooltip>
        
    )
}

export function TrashItem({table, filename}) {
    const [dialogOpen, setDialogOpen] = React.useState(false);
    let location = useLocation();
    let navigate = useNavigate();

    return (
        <>
            <Tooltip title="Trash">
                <IconButton onClick={(e) => { e.stopPropagation(); setDialogOpen(true); }}>
                    <DeleteIcon />
                </IconButton>
            </Tooltip>
            

            <Dialog open={dialogOpen} onClose={() => setDialogOpen(false)}>
                <DialogTitle>Put {filename} in the trash?</DialogTitle>
                <DialogContent>
                    <DialogContentText>Trashed items will be permanently deleted in 7 days!</DialogContentText>
                </DialogContent>
                <DialogActions>
                    <Button
                        onClick={(e) => { 
                            e.stopPropagation();
                            FileService.TrashFile(table, filename);
                            setDialogOpen(false);
                            if (location.pathname.split("/").length > 2) { navigate("../") }
                        }}
                    >
                        Yes
                    </Button>
                    <Button 
                        onClick={(e) => { e.stopPropagation(); setDialogOpen(false) }} 
                        autoFocus>
                            No
                    </Button>
                </DialogActions>
            </Dialog>
        </>
    )
}

export function RestoreItem({table, filename}) {
    const [dialogOpen, setDialogOpen] = React.useState(false);
    let location = useLocation();
    let navigate = useNavigate();

    return (
        <>
            <Tooltip title="Restore from trash">
                <IconButton onClick={(e) => { e.stopPropagation(); setDialogOpen(true); }}>
                    <RestoreIcon />
                </IconButton>
            </Tooltip>

            <Dialog open={dialogOpen} onClose={() => setDialogOpen(false)}>
                <DialogTitle>Restore {filename} from the trash?</DialogTitle>
                <DialogContent>
                    <DialogContentText>Make sure to favorite {filename} to prevent it from being automatically deleted in the future!</DialogContentText>
                </DialogContent>
                <DialogActions>
                    <Button
                        onClick={(e) => { 
                            e.stopPropagation();
                            FileService.RestoreFile(table, filename);
                            setDialogOpen(false);
                            if (location.pathname.split("/").length > 2) { navigate("../") }
                        }}
                        autoFocus
                    >
                        Yes
                    </Button>
                    <Button 
                        onClick={(e) => { e.stopPropagation(); setDialogOpen(false) }}
                    >
                            No
                    </Button>
                </DialogActions>
            </Dialog>
        </>
    )
}

export function DeleteItem({folder, filename}) {
    const [dialogOpen, setDialogOpen] = React.useState(false);
    let location = useLocation();
    let navigate = useNavigate();

    return (
        <>
            <Tooltip title="Delete permanently">
                <IconButton onClick={(e) => { e.stopPropagation(); setDialogOpen(true); }}>
                    <DeleteForeverIcon />
                </IconButton>
            </Tooltip>

            <Dialog open={dialogOpen} onClose={() => setDialogOpen(false)}>
                <DialogTitle>Permanently delete {filename}?</DialogTitle>
                <DialogContent>
                    <DialogContentText>Deleted files can't be recovered!</DialogContentText>
                </DialogContent>
                <DialogActions>
                    <Button 
                        onClick={(e) => {
                            e.stopPropagation();
                            FileService.DeleteFile(folder, filename);
                            setDialogOpen(false);
                            if (location.pathname.split("/").length > 2) { navigate("../") }
                        }}
                    >
                        Yes
                    </Button>
                    <Button onClick={(e) => { e.stopPropagation(); setDialogOpen(false) }} autoFocus>No</Button>
                </DialogActions>
            </Dialog>
        </>
    )
}

export function RevealItem({folder, filename}) {
    return (
        <Tooltip title="Reveal in folder">
            <IconButton onClick={() => FileService.RevealFile(folder, filename)}>
                <FolderOpenIcon />
            </IconButton>
        </Tooltip>
    )
}