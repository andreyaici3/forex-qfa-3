import { useTheme } from '@mui/material/styles';

// ==============================|| LOGO SVG — QFA - AUTOTRADE ||============================== //

export default function Logo() {
  const theme = useTheme();
  const primary = theme.palette.primary.main;
  const textColor = theme.palette.mode === 'dark' ? '#FFFFFF' : '#102A43';
  const mutedColor = theme.palette.mode === 'dark' ? '#9FB3C8' : '#486581';

  return (
    <svg width="190" height="34" viewBox="0 0 190 34" fill="none" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="QFA - Autotrade">
      <rect x="0" y="3" width="28" height="28" rx="7" fill={primary} />
      <path d="M6.5 22.5L11 17.5L15 20.5L21.5 11.5" stroke="#FFFFFF" strokeWidth="2.4" strokeLinecap="round" strokeLinejoin="round" />
      <circle cx="21.5" cy="11.5" r="2.1" fill="#FFFFFF" />
      <text x="35" y="24" fontFamily="Inter, Roboto, Arial, sans-serif" fontSize="18" fontWeight="800" fill={textColor} letterSpacing="0.2">
        QFA
        <tspan fontSize="15" fontWeight="600" fill={mutedColor} letterSpacing="0.2">
          {' - Autotrade'}
        </tspan>
      </text>
    </svg>
  );
}
