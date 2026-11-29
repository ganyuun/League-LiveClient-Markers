import Button from '@mui/material/Button'
import IconButton from '@mui/material/IconButton';
import DeleteIcon from '@mui/icons-material/Delete';
import FolderOpenIcon from '@mui/icons-material/FolderOpen';
import Dialog from '@mui/material/Dialog';
import DialogTitle from '@mui/material/DialogTitle';
import DialogContent from '@mui/material/DialogContent';
import DialogContentText from '@mui/material/DialogContentText';
import DialogActions from '@mui/material/DialogActions';
import { FileService } from "../../../bindings/LiveClient"
import { useLocation, useNavigate } from 'react-router'
import React from "react"

export function DeleteItem({folder, filename}) {
    const [dialogOpen, setDialogOpen] = React.useState(false);
    let location = useLocation();
    let navigate = useNavigate();

    return (
        <>
            <IconButton onClick={(e) => { e.stopPropagation(); setDialogOpen(true) }}>
                <DeleteIcon />
            </IconButton>

            <Dialog open={dialogOpen} onClose={() => setDialogOpen(false)}>
                <DialogTitle>Delete {filename} from {folder}?</DialogTitle>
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
        <IconButton onClick={() => FileService.RevealFile(folder, filename)}>
            <FolderOpenIcon />
        </IconButton>
    )
}