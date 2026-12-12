// 邮件与调试模式共用发码接口。提示中的有效期取自当次响应。
export type EmailCode = { expires_in: number; cooldown: number; debug_code?: string };

export function codeLifetime(seconds: number) {
  if (!(seconds > 0)) return "";
  const duration = seconds % 60 === 0 ? `${seconds / 60} 分钟` : `${seconds} 秒`;
  return `验证码在 ${duration}内有效。`;
}
