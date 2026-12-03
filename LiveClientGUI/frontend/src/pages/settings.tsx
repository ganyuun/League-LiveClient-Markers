import { SettingsService } from '../../bindings/LiveClient'
import NumberField from '../components/ui/NumberField'
import Typography from '@mui/material/Typography'
import Box from '@mui/material/Box'
import TextField from '@mui/material/TextField';
import Button from '@mui/material/Button'
import React from 'react'

type SettingsInterface = {
    username: string;
    tagline: string;
    vodFolderSizeLimit: number;
}

export default function Settings() {
    const [settings, setSettings] = React.useState<SettingsInterface | null>(null);
    const [username, setUsername] = React.useState<string>("");
    const [tagline, setTagline] = React.useState<string>("");
    const [sizeLimit, setSizeLimit] = React.useState<number>(10);
    
    React.useEffect(() => {
        const loadSettings = async () => {
            const existingSettings = (await SettingsService.ReadSettings()) as SettingsInterface
            setSettings(existingSettings);
            setUsername(existingSettings.username);
            setTagline(existingSettings.tagline);
            setSizeLimit(existingSettings.vodFolderSizeLimit);
        }

        loadSettings()
    }, []);


    const disableSaveButton = () => {
        if (settings) {
            if (
                (username && tagline && sizeLimit) && 
                (username != settings.username || tagline != settings.tagline || sizeLimit != settings.vodFolderSizeLimit )
            ) { return false; }

            return true
        }

        return false
    }

    const handleSaveClick = () => {
        if (settings) {
            SettingsService.UpdateSettings({"username": username, "tagline": tagline, "vodFolderSizeLimit": sizeLimit})
            
            const newSettings: SettingsInterface = {username: username, tagline: tagline, vodFolderSizeLimit: sizeLimit}
            setSettings(newSettings);
        }
    }

    if (!settings) {
        return <Typography>Loading...</Typography>
    }

    return (
        <>
            <Typography variant="h4" sx={{ fontWeight: 'bold', marginBottom: 2 }}>Settings</Typography>

            <Typography variant="body1" sx={{ marginBottom: 1 }}>League of Legends username and tagline:</Typography>

            <Box sx={{ display: "flex", flexDirection: "row", marginBottom: 3, gap: 2 }}>
                <TextField
                    label="Username"
                    defaultValue={username}
                    onChange={ (e) => setUsername(e.target.value) }
                    required
                />

                <TextField
                    label="Tagline"
                    defaultValue={tagline}
                    onChange={ (e) => setTagline(e.target.value) }
                    required
                />

            </Box>

            <Typography variant="body1" sx={{ marginBottom: 1 }}>Maximum VOD folder size (GB):</Typography>

            <NumberField
                label="Size Limit (GB)"
                min={5}
                max={100}
                defaultValue={sizeLimit}
                onValueChange={(e) => { if (e) { setSizeLimit(e); } }}
                required
            />

            <Box sx={{ display: "flex", marginTop: 3 }}>
                <Button 
                    disabled={disableSaveButton()}
                    variant="contained"
                    onClick={handleSaveClick}
                >
                    Save
                </Button>
            </Box>
        </>
    )

}