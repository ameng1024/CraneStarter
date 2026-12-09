import { createStyles } from 'antd-style';

const useStyles = createStyles(({ token }) => {
  return {
    standardList: {
      '.ant-card-head': { borderBottom: 'none' },
      '.ant-card-head-title': { padding: '24px 0', lineHeight: '32px' },
      '.ant-card-extra': { padding: '24px 0' },
      '.ant-list-pagination': { marginTop: '24px', textAlign: 'right' },
      '.ant-avatar-lg': { width: '48px', height: '48px', lineHeight: '48px' },
      [`@media screen and (max-width: ${token.screenXS}px)`]: {
        '.ant-list-item-content': {
          display: 'block',
          flex: 'none',
          width: '100%',
        },
        '.ant-list-item-action': {
          marginLeft: '0',
        },
      },
    },
    headerInfo: {
      position: 'relative',
      textAlign: 'center',
      '& > span': {
        display: 'inline-block',
        marginBottom: '4px',
        color: token.colorTextSecondary,
        fontSize: token.fontSize,
        lineHeight: '22px',
      },
      '& > p': {
        margin: '0',
        color: token.colorTextHeading,
        fontSize: '24px',
        lineHeight: '32px',
      },
      '& > em': {
        position: 'absolute',
        top: '0',
        right: '0',
        width: '1px',
        height: '56px',
        backgroundColor: token.colorSplit,
      },
      [`@media screen and (max-width: ${token.screenSM}px)`]: {
        marginBottom: '16px',
        '& > em': {
          display: 'none',
        },
      },
    },
    // 注册时间 / 最近登录两列固定宽度，避免「从未登录」把标签挤歪
    listContent: {
      display: 'flex',
      alignItems: 'flex-start',
      gap: '32px',
      [`@media screen and (max-width: ${token.screenMD}px)`]: {
        flexDirection: 'column',
        gap: '8px',
      },
    },
    listContentItem: {
      minWidth: '190px',
      color: token.colorTextSecondary,
      fontSize: token.fontSize,
      '> span': { lineHeight: '20px' },
      '> p': { marginTop: '4px', marginBottom: '0', lineHeight: '22px' },
    },
    extraContent: {
      display: 'flex',
      gap: '8px',
      alignItems: 'center',
      [`@media screen and (max-width: ${token.screenSM}px)`]: {
        flexDirection: 'column',
        alignItems: 'stretch',
      },
    },
    extraContentSearch: {
      width: '272px',
      [`@media screen and (max-width: ${token.screenSM}px)`]: {
        width: '100%',
      },
    },
    listCard: {
      [`@media screen and (max-width: ${token.screenMD}px)`]: {
        '.ant-list-item': {
          flexWrap: 'wrap',
        },
      },
    },
    standardListForm: {
      '.ant-form-item': {
        marginBottom: '16px',
      },
    },
    userMeta: {
      display: 'flex',
      alignItems: 'center',
      gap: '8px',
      flexWrap: 'wrap',
    },
    username: {
      color: token.colorTextTertiary,
      fontSize: token.fontSizeSM,
    },
  };
});

export default useStyles;
