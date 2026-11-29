import Typography from "@mui/material/Typography";
import Box from "@mui/material/Box"
import { CSSProperties } from "@mui/material/styles";
import { Video, VideoSkin } from "@videojs/react/video";
import { createPlayer, timeFeature, volumeFeature, playbackFeature, 
    controlsFeature, pipFeature, fullscreenFeature } from '@videojs/react'
import { useSearchParams } from "react-router-dom";
import { MediaService } from "../../../bindings/LiveClient";
import { DeleteItem, RevealItem } from "../../components/ui/interactFileButton"
import React from "react";

const { Player } = createPlayer({
    features: [volumeFeature, timeFeature, playbackFeature, controlsFeature, pipFeature, fullscreenFeature]
});

export function WatchClip() {
    const [searchParams] = useSearchParams();
    const filename = searchParams.get('filename');
    const [src, setSrc] = React.useState<string>("");

    React.useEffect(() => {
        if (filename) {
            MediaService.GetClipURL(filename).then((url) => setSrc(url));
        }
    }, [filename]);

    if (!src) return (
        <>
            <Typography variant="h5" sx={{ fontWeight: 'bold', marginBottom: 2 }}>{filename}</Typography>
            <Typography variant="body1">Loading...</Typography>
        </>
    )

    return (
        <>
            <Box sx={{ display: "flex", justifyContent: "space-between" }}>
                <Typography variant="h5" sx={{ fontWeight: 'bold', marginBottom: 2 }}>{filename}</Typography>
                <Box>
                    <DeleteItem filename={filename} folder="clips" />
                    <RevealItem filename={filename} folder="clips" />
                </Box>
            </Box>
            <Player>
                <VideoSkin style={{ width: '100%', height: '90%', aspectRatio: '16 / 9', '--media-controls-before-start': 'visible' } as CSSProperties}>
                    <Video src={src} playsInline  />
                </VideoSkin>
            </Player>
        </>
    )
}