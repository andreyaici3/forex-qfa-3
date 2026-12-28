import PropTypes from 'prop-types';

import Box from '@mui/material/Box';

// ==============================|| ANIMATION BUTTON ||============================== //

export default function AnimateButton({ children, type = 'scale', direction = 'right', offset = 10, scale = { hover: 1, tap: 0.9 } }) {
  const hoverTransform = (() => {
    switch (type) {
      case 'rotate':
        return undefined;
      case 'slide':
        if (direction === 'up') return `translateY(-${offset}px)`;
        if (direction === 'down') return `translateY(${offset}px)`;
        if (direction === 'left') return `translateX(-${offset}px)`;
        return `translateX(${offset}px)`;
      case 'scale':
      default: {
        const hoverScale = typeof scale === 'number' ? scale : scale?.hover;
        return hoverScale && hoverScale !== 1 ? `scale(${hoverScale})` : undefined;
      }
    }
  })();

  const tapScale = typeof scale === 'number' ? scale : scale?.tap;

  return (
    <Box
      sx={{
        display: 'inline-flex',
        transition: 'transform 160ms ease',
        ...(hoverTransform && { '&:hover': { transform: hoverTransform } }),
        ...(type === 'scale' && tapScale && { '&:active': { transform: `scale(${tapScale})` } }),
        ...(type === 'rotate' && {
          animation: 'qfa-spin 2s linear infinite',
          '@keyframes qfa-spin': { from: { transform: 'rotate(0deg)' }, to: { transform: 'rotate(360deg)' } }
        })
      }}
    >
      {children}
    </Box>
  );
}

AnimateButton.propTypes = {
  children: PropTypes.node,
  type: PropTypes.oneOf(['slide', 'scale', 'rotate']),
  direction: PropTypes.oneOf(['up', 'down', 'left', 'right']),
  offset: PropTypes.number,
  scale: PropTypes.oneOfType([PropTypes.number, PropTypes.object])
};
