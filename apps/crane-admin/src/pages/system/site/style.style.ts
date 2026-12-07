import { createStyles } from 'antd-style';

const useStyles = createStyles(({ token, css }) => ({
  page: css`
    .ant-card-head {
      border-bottom: none;
    }
  `,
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
      '& > em': { display: 'none' },
    },
  },
  toolbar: css`
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 12px;
    justify-content: flex-end;
    margin-bottom: 20px;
  `,
  positionSelect: css`
    width: 132px;
  `,
  search: css`
    width: 220px;
  `,
  bannerGrid: css`
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
    gap: 16px;
  `,
  bannerCard: css`
    border: 1px solid ${token.colorBorderSecondary};
    border-radius: ${token.borderRadiusLG}px;
    overflow: hidden;
    background: ${token.colorBgContainer};
    transition: box-shadow 0.2s, transform 0.2s;
    &:hover {
      box-shadow: ${token.boxShadowTertiary};
      transform: translateY(-2px);
    }
  `,
  bannerThumb: css`
    position: relative;
    aspect-ratio: 16 / 9;
    background: ${token.colorFillQuaternary};
    img {
      width: 100%;
      height: 100%;
      object-fit: cover;
      display: block;
    }
  `,
  statusTag: css`
    position: absolute;
    top: 8px;
    left: 8px;
    margin: 0;
  `,
  sortBadge: css`
    position: absolute;
    top: 8px;
    right: 8px;
    padding: 0 8px;
    border-radius: 10px;
    color: #fff;
    font-size: 12px;
    line-height: 20px;
    background: rgba(0, 0, 0, 0.45);
  `,
  carouselBadge: css`
    position: absolute;
    right: 8px;
    bottom: 8px;
    padding: 0 8px;
    border-radius: 10px;
    color: #fff;
    font-size: 12px;
    line-height: 20px;
    background: rgba(0, 0, 0, 0.55);
  `,
  bannerBody: css`
    padding: 12px 14px 10px;
  `,
  bannerTitle: css`
    font-weight: 600;
    font-size: 15px;
    color: ${token.colorTextHeading};
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  `,
  meta: css`
    margin-top: 4px;
    font-size: 12px;
    color: ${token.colorTextSecondary};
  `,
  linkText: css`
    margin-top: 4px;
    font-size: 12px;
    color: ${token.colorTextTertiary};
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  `,
  cardFooter: css`
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin-top: 10px;
    padding-top: 10px;
    border-top: 1px solid ${token.colorSplit};
  `,
  ugGrid: css`
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(420px, 1fr));
    gap: 16px;
  `,
  ugCard: css`
    display: flex;
    flex-direction: column;
    border: 1px solid ${token.colorBorderSecondary};
    border-radius: ${token.borderRadiusLG}px;
    overflow: hidden;
    background: ${token.colorBgContainer};
    transition: box-shadow 0.2s, transform 0.2s;
    &:hover {
      box-shadow: ${token.boxShadowTertiary};
      transform: translateY(-2px);
    }
  `,
  ugThumb: css`
    position: relative;
    width: 100%;
    aspect-ratio: 4 / 1;
    background: ${token.colorFillQuaternary};
    img {
      width: 100%;
      height: 100%;
      object-fit: cover;
      display: block;
    }
    .ant-tag {
      position: absolute;
      top: 8px;
      left: 8px;
      margin: 0;
    }
  `,
  ugBody: css`
    display: flex;
    flex-direction: column;
    gap: 2px;
    padding: 10px 14px 10px;
  `,
  ugTitle: css`
    font-weight: 600;
    color: ${token.colorTextHeading};
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  `,
  ugFooter: css`
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin-top: 8px;
    padding-top: 8px;
    border-top: 1px solid ${token.colorSplit};
  `,
  empty: css`
    padding: 48px 0;
  `,
}));

export default useStyles;
