import PropTypes from 'prop-types';
import { useEffect, useState } from 'react';

import Box from '@mui/material/Box';
import Skeleton from '@mui/material/Skeleton';
import Typography from '@mui/material/Typography';

import { fetchBlob } from 'api/client';

// AuthImage memuat gambar via fetch + Authorization header (blob URL).
export default function AuthImage({ src, alt, sx, onClick, onLoaded }) {
  const [url, setUrl] = useState('');
  const [error, setError] = useState('');

  useEffect(() => {
    let active = true;
    let objectUrl = '';
    setUrl('');
    setError('');
    if (!src) return undefined;
    fetchBlob(src)
      .then((blob) => {
        if (!active) return;
        objectUrl = URL.createObjectURL(blob);
        setUrl(objectUrl);
        onLoaded?.(objectUrl);
      })
      .catch((err) => {
        if (active) setError(err.message || 'Gagal memuat gambar');
      });
    return () => {
      active = false;
      if (objectUrl) URL.revokeObjectURL(objectUrl);
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [src]);

  if (error) {
    return (
      <Box sx={{ p: 2, border: '1px dashed', borderColor: 'divider', borderRadius: 1, ...sx }}>
        <Typography variant="caption" color="error">
          {error}
        </Typography>
      </Box>
    );
  }
  if (!url) {
    return <Skeleton variant="rectangular" width="100%" height={180} sx={{ borderRadius: 1, ...sx }} />;
  }
  return (
    <Box
      component="img"
      src={url}
      alt={alt || 'signal'}
      onClick={onClick ? () => onClick(url) : undefined}
      sx={{
        width: '100%',
        maxHeight: 420,
        objectFit: 'contain',
        bgcolor: 'action.hover',
        borderRadius: 1,
        cursor: onClick ? 'zoom-in' : 'default',
        ...sx
      }}
    />
  );
}

AuthImage.propTypes = {
  src: PropTypes.string,
  alt: PropTypes.string,
  sx: PropTypes.object,
  onClick: PropTypes.func,
  onLoaded: PropTypes.func
};
