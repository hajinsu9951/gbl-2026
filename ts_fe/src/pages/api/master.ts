import type { NextApiRequest, NextApiResponse } from 'next';

// 같은 노트북에서 도는 Go 서버로 넘긴다. 다른 곳에 서버가 있으면 .env.local 에 GBL_API_ORIGIN=http://주소:8080 을 적는다.
const API_URL = (process.env.GBL_API_ORIGIN || 'http://127.0.0.1:8080') + '/api/master/';

export default async function handler(req: NextApiRequest, res: NextApiResponse) {
  try {
    if (req.method === 'GET') {
      // 마스터 정보 조회
      const r = await fetch(API_URL, { method: 'GET' });
      const data = await r.json();
      return res.status(r.status).json(data);
    }
    if (req.method === 'POST') {
      // 마스터 정보 수정(전체 관리자 비밀번호를 그대로 넘긴다)
      const r = await fetch(API_URL, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'X-Master-Password': String(req.headers['x-master-password'] || ''),
        },
        body: JSON.stringify(req.body),
      });
      const data = await r.json();
      return res.status(r.status).json(data);
    }
  } catch (e) {
    return res.status(502).json({ error: 'GBL 서버(go_api)에 연결하지 못했습니다.' });
  }
  return res.status(405).end();
}
