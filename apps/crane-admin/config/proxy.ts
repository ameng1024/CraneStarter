/**
 * @name 代理的配置
 * @see 在生产环境 代理是无法生效的，所以这里没有生产环境的配置
 * -------------------------------
 * The agent cannot take effect in the production environment
 * so there is no configuration of the production environment
 * For details, please see
 * https://pro.ant.design/docs/deploy
 *
 * @doc https://umijs.org/docs/guides/proxy
 */
/**
 * 本地开发直连 CraneStarter 后端（services/gin-template）。
 * 后台挂在 /admin 下，请求带 `/admin/api` 前缀，这里改写成后端的 `/api`。
 * 后端 8080 被别的服务占用时用 ADMIN_API_TARGET 换端口，例如
 * `ADMIN_API_TARGET=http://127.0.0.1:18080 npm start`。
 */
const API_TARGET = process.env.ADMIN_API_TARGET || 'http://127.0.0.1:8080';

export default {
  dev: {
    '/legal/': {
      target: process.env.ADMIN_WEB_TARGET || 'http://127.0.0.1:3000',
      changeOrigin: true,
    },
    '/admin/api/': {
      target: API_TARGET,
      changeOrigin: true,
      pathRewrite: { '^/admin/api': '/api' },
    },
    '/api/': {
      target: API_TARGET,
      changeOrigin: true,
    },
    '/uploads/': {
      target: API_TARGET,
      changeOrigin: true,
    },
  },
  /**
   * @name 详细的代理配置
   * @doc https://github.com/chimurai/http-proxy-middleware
   */
  test: {
    // localhost:8000/api/** -> https://pro-api.ant-design-demo.workers.dev/api/**
    '/api/': {
      target: 'https://pro-api.ant-design-demo.workers.dev',
      changeOrigin: true,
    },
  },
  pre: {
    '/api/': {
      target: 'your pre url',
      changeOrigin: true,
    },
  },
};
