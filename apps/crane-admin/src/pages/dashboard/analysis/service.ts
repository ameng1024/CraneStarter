import type { AnalysisData } from './data';
import { mockAnalysisData } from './mockData';

/**
 * 首页分析图表目前没有真实指标来源，直接使用本地演示数据。
 * 不再请求 `/api/fake_analysis_chart_data`，避免生产环境 404 弹窗。
 */
export async function fakeChartData(): Promise<{ data: AnalysisData }> {
  return { data: mockAnalysisData };
}
