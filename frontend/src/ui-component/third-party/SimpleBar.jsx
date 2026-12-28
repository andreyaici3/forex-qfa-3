import PropTypes from 'prop-types';

import Box from '@mui/material/Box';

// ==============================|| SIMPLE SCROLL BAR  ||============================== //

export default function SimpleBarScroll({ children, sx, ...other }) {
  return (
    <Box
      sx={[
        { flexGrow: 1, height: '100%', overflow: 'auto' },
        ...(Array.isArray(sx) ? sx : [sx])
      ]}
      {...other}
    >
      {children}
    </Box>
  );
}

SimpleBarScroll.propTypes = { children: PropTypes.any, sx: PropTypes.any };
