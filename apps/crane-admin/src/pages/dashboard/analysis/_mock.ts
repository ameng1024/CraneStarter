import type { Request, Response } from 'express';
import { mockAnalysisData } from './mockData';

export default {
  'GET  /api/fake_analysis_chart_data': (_: Request, res: Response) =>
    res.json({ data: mockAnalysisData }),
};
