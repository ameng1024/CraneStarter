import { createStyles } from 'antd-style';

export const useStyles = createStyles(({ css, token }) => ({
  layout: css`
    display: flex;
    gap: 16px;
    height: 100%;
    min-height: 0;

    @media (max-width: 1100px) {
      flex-direction: column;
    }
  `,

  chat: css`
    width: 420px;
    flex: none;
    display: flex;
    flex-direction: column;
    overflow: hidden;
    background: ${token.colorBgContainer};
    border: 1px solid ${token.colorBorderSecondary};
    border-radius: ${token.borderRadiusLG}px;

    @media (max-width: 1100px) {
      width: 100%;
      max-height: 52%;
    }
  `,

  chatHeader: css`
    padding: ${token.paddingMD}px ${token.paddingMD}px 0;
    display: flex;
    align-items: center;
    justify-content: space-between;
  `,

  messages: css`
    flex: 1;
    min-height: 0;
    overflow-y: auto;
    padding: ${token.paddingMD}px;
  `,

  empty: css`
    display: flex;
    flex-direction: column;
    gap: ${token.marginSM}px;
    padding: ${token.paddingMD}px 0;
  `,

  quick: css`
    display: flex;
    flex-wrap: wrap;
    gap: ${token.marginXS}px;
  `,

  composer: css`
    padding: ${token.paddingSM}px ${token.paddingMD}px ${token.paddingMD}px;
    border-top: 1px solid ${token.colorBorderSecondary};
  `,

  preview: css`
    flex: 1;
    min-width: 0;
    display: flex;
    flex-direction: column;
    overflow: hidden;
    background: ${token.colorBgContainer};
    border: 1px solid ${token.colorBorderSecondary};
    border-radius: ${token.borderRadiusLG}px;
  `,

  previewHeader: css`
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: ${token.marginSM}px;
    padding: ${token.paddingSM}px ${token.paddingMD}px;
    border-bottom: 1px solid ${token.colorBorderSecondary};
  `,

  previewContent: css`
    flex: 1;
    min-height: 0;
    overflow: auto;
    padding: ${token.paddingLG}px;
    background: ${token.colorBgLayout};
  `,

  previewBody: css`
    display: flex;
    flex-direction: column;
    gap: ${token.marginXS}px;
    padding: ${token.paddingLG}px;
    background: ${token.colorBgContainer};
    border: 1px solid ${token.colorBorderSecondary};
    border-radius: ${token.borderRadiusLG}px;
  `,

  blocks: css`
    margin-top: ${token.marginSM}px;
  `,

  centered: css`
    height: 100%;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: ${token.marginSM}px;
    text-align: center;
  `,
}));
