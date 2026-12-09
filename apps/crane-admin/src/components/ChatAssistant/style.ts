import { createStyles } from 'antd-style';

export const useStyles = createStyles(({ css, token }) => ({
  root: css`
    display: flex;
    flex: 1;
    min-height: 0;
    overflow: hidden;
    background: ${token.colorBgContainer};
    border: 1px solid ${token.colorBorderSecondary};
    border-radius: ${token.borderRadiusLG}px;
  `,

  sidebar: css`
    width: 260px;
    flex: none;
    background: ${token.colorBgLayout};
    border-right: 1px solid ${token.colorBorderSecondary};
    display: flex;
    flex-direction: column;
    overflow: hidden;
    padding: ${token.paddingXS}px;

    @media (max-width: 768px) {
      display: none;
    }
  `,

  main: css`
    flex: 1;
    display: flex;
    flex-direction: column;
    overflow: hidden;
    min-width: 0;
    background: ${token.colorBgContainer};
  `,

  messages: css`
    flex: 1;
    overflow-y: auto;
    padding: ${token.paddingMD}px;
    display: flex;
    flex-direction: column;
    align-items: center;

    > * {
      width: 100%;
    }
  `,

  footer: css`
    padding: ${token.paddingMD}px;
    border-top: 1px solid ${token.colorBorderSecondary};
    display: flex;
    justify-content: center;
  `,


  emptyState: css`
    flex: 1;
    display: flex;
    flex-direction: column;
    padding: ${token.paddingLG}px;
    overflow-y: auto;
  `,

  emptyInner: css`
    width: 100%;
    max-width: 940px;
    margin: 0 auto;
    padding-top: ${token.paddingXL}px;
    display: flex;
    flex-direction: column;
    gap: ${token.marginXL}px;
  `,

  emptyComposer: css`
    width: 100%;
    max-width: 940px;
    margin: auto auto 0;
    padding-top: ${token.paddingXL}px;
  `,

  promptIndex: css`
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 16px;
    font-weight: 600;
    color: ${token.colorPrimary};
  `,

  brandIcon: css`
    width: 56px;
    height: 56px;
    border-radius: ${token.borderRadiusLG}px;
    object-fit: cover;
    box-shadow: ${token.boxShadowTertiary};
  `,
}));
