import { createStyles } from 'antd-style';

const useStyles = createStyles(({ token }) => {
  return {
    articleTitle: {
      color: token.colorTextHeading,
      fontWeight: 500,
      fontSize: token.fontSize,
      lineHeight: '22px',
    },
    articleSummary: {
      marginTop: 4,
      color: token.colorTextTertiary,
      fontSize: token.fontSizeSM,
      lineHeight: '20px',
      overflow: 'hidden',
      textOverflow: 'ellipsis',
      whiteSpace: 'nowrap',
      maxWidth: 420,
    },
  };
});

export default useStyles;
