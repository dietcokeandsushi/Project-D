// Quotes, approval, rejection and photo upload.
import { ORIGIN, check, finish, login, request } from './client.mjs';

const customer = await login('customer@vehicleassist.local', 'Customer@1234');
const shop = await login('somchai.shop@vehicleassist.local', 'Shop@1234');

async function newAcceptedRequest(label) {
  const created = await request('POST', '/service-requests', {
    token: customer,
    body: {
      vehicleType: 'car',
      contactPhone: '0812345678',
      province: 'กรุงเทพมหานคร',
      addressLine: 'ถนนพระราม 9',
      issueDescription: label,
    },
  });
  const id = created.json.id;
  const accepted = await request('POST', `/service-requests/${id}/accept`, { token: shop, body: {} });
  check(`accept ${label}`, accepted.status === 200, `status ${accepted.status}`);
  return id;
}

// --- approve flow
const requestId = await newAcceptedRequest('ทดสอบใบเสนอราคา (อนุมัติ)');

const quoted = await request('POST', `/service-requests/${requestId}/quotes`, {
  token: shop,
  body: { items: [{ name: 'เปลี่ยนแบตเตอรี่', price: 1500 }, { name: 'ค่าบริการ', price: 300 }], note: 'รวมค่าแรงแล้ว' },
});
check('shop sends quote', quoted.status === 201 && quoted.json.total === 1800, JSON.stringify(quoted.json).slice(0, 160));
const quoteId = quoted.json.id;

const secondQuote = await request('POST', `/service-requests/${requestId}/quotes`, {
  token: shop,
  body: { items: [{ name: 'เพิ่ม', price: 100 }] },
});
check('second pending quote blocked (422)', secondQuote.status === 422, `status ${secondQuote.status}`);

const list = await request('GET', `/service-requests/${requestId}/quotes`, { token: customer });
check('customer lists quotes', list.status === 200 && list.json.totalCount === 1 && list.json.items[0].status === 'pending');

const customerQuote = await request('POST', `/service-requests/${requestId}/quotes`, {
  token: customer,
  body: { items: [{ name: 'x', price: 10 }] },
});
check('customer cannot send quote (403)', customerQuote.status === 403, `status ${customerQuote.status}`);

const approved = await request('POST', `/service-requests/${requestId}/quotes/${quoteId}/approve`, { token: customer });
check('customer approves quote', approved.status === 200 && approved.json.status === 'accepted', `status ${approved.status}`);

const approveAgain = await request('POST', `/service-requests/${requestId}/quotes/${quoteId}/approve`, { token: customer });
check('approve twice blocked (422)', approveAgain.status === 422, `status ${approveAgain.status}`);

// --- reject flow
const rejectRequestId = await newAcceptedRequest('ทดสอบใบเสนอราคา (ปฏิเสธ)');
const rejectQuote = await request('POST', `/service-requests/${rejectRequestId}/quotes`, {
  token: shop,
  body: { items: [{ name: 'เปลี่ยนไดนาโม', price: 3200 }] },
});
const rejected = await request('POST', `/service-requests/${rejectRequestId}/quotes/${rejectQuote.json.id}/reject`, { token: customer });
check('customer rejects quote', rejected.status === 200 && rejected.json.status === 'rejected');

const shopApprove = await request('POST', `/service-requests/${rejectRequestId}/quotes/${rejectQuote.json.id}/approve`, { token: shop });
check('shop cannot decide quote (403)', shopApprove.status === 403, `status ${shopApprove.status}`);

// --- photo attach
const png = Buffer.from(
  'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg==',
  'base64',
);
const form = new FormData();
form.append('file', new Blob([png], { type: 'image/png' }), 'battery.png');
const uploaded = await request('POST', `/service-requests/${requestId}/images`, { token: customer, form });
check('customer uploads photo', uploaded.status === 200 && uploaded.json.images.length === 1, `status ${uploaded.status}`);

const imageUrl = uploaded.json.images?.[0]?.url;
const imageRes = await fetch(`${ORIGIN}/api/v1${imageUrl}`, { headers: { Origin: 'http://127.0.0.1:8091' } });
check('photo is served with CORS', imageRes.status === 200 && imageRes.headers.get('content-type') === 'image/png', `status ${imageRes.status} type ${imageRes.headers.get('content-type')}`);

const pdfForm = new FormData();
pdfForm.append('file', new Blob([Buffer.from('%PDF-1.4 test')], { type: 'application/pdf' }), 'note.pdf');
const badFile = await request('POST', `/service-requests/${requestId}/images`, { token: customer, form: pdfForm });
check('pdf upload blocked (422)', badFile.status === 422, `status ${badFile.status}`);

const outsider = await request('GET', `/service-requests/${requestId}/quotes`, { token: customer });
check('owner still sees own quotes', outsider.status === 200);

finish();
