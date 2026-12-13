// Repair history and maintenance reminders.
import { check, finish, login, request } from './client.mjs';

const customer = await login('customer@vehicleassist.local', 'Customer@1234');
const shop = await login('somchai.shop@vehicleassist.local', 'Shop@1234');

// --- a vehicle with history and a vehicle without history
const stamp = Date.now().toString().slice(-6);
const createdVehicle = await request('POST', '/vehicles', {
  token: customer,
  body: {
    vehicleType: 'car',
    brand: 'Toyota',
    model: 'Yaris',
    year: 2020,
    plateNumber: `ทก ${stamp}`,
    currentMileage: 88000,
  },
});
const vehicleId = createdVehicle.json.id;
check('create vehicle', createdVehicle.status === 201 && Boolean(vehicleId), `status ${createdVehicle.status}`);

const noHistoryVehicle = await request('POST', '/vehicles', {
  token: customer,
  body: {
    vehicleType: 'motorcycle',
    brand: 'Honda',
    model: 'Wave',
    year: 2021,
    plateNumber: `กข ${stamp}`,
    currentMileage: 12000,
  },
});
const freshVehicleId = noHistoryVehicle.json.id;
check('create second vehicle', noHistoryVehicle.status === 201, `status ${noHistoryVehicle.status} ${JSON.stringify(noHistoryVehicle.json.errors ?? '')}`);

// --- a finished job with an approved quote and a review
const createdRequest = await request('POST', '/service-requests', {
  token: customer,
  body: {
    vehicleId,
    vehicleType: 'car',
    contactPhone: '0812345678',
    province: 'กรุงเทพมหานคร',
    addressLine: 'ถนนพระราม 9',
    issueDescription: 'ทดสอบประวัติการซ่อม',
    serviceCodes: ['BRAKE_PAD_REPLACE'],
  },
});
const requestId = createdRequest.json.id;
check('create request with vehicle', createdRequest.status === 201 && Boolean(requestId), `status ${createdRequest.status}`);

await request('POST', `/service-requests/${requestId}/accept`, { token: shop, body: {} });

// The shop quotes and the customer approves before the job is finished.
const quote = await request('POST', `/service-requests/${requestId}/quotes`, {
  token: shop,
  body: { items: [{ name: 'เปลี่ยนผ้าเบรก', price: 1200 }, { name: 'ค่าบริการ', price: 300 }], note: '' },
});
check('create quote', quote.status === 201, `status ${quote.status} ${JSON.stringify(quote.json.errors ?? '')}`);
const approved = await request('POST', `/service-requests/${requestId}/quotes/${quote.json.id}/approve`, { token: customer, body: {} });
check('approve quote', approved.status === 200, `status ${approved.status}`);

for (const status of ['onTheWay', 'arrived', 'completed']) {
  const moved = await request('PUT', `/service-requests/${requestId}/status`, { token: shop, body: { status } });
  check(`status -> ${status}`, moved.status === 200, `status ${moved.status}`);
}

const review = await request('POST', `/service-requests/${requestId}/review`, {
  token: customer,
  body: { rating: 4, comment: 'งานเร็ว ราคาโอเค' },
});
check('create review', review.status === 201, `status ${review.status}`);

// --- repair history
const history = await request('GET', '/repair-history?pageSize=50', { token: customer });
check('history 200', history.status === 200, `status ${history.status}`);
const item = (history.json.items ?? []).find((entry) => entry.requestId === requestId);
check('history has the finished job', Boolean(item), `total ${history.json.totalCount}`);
if (item) {
  check('history shop name', item.shopName === 'อู่ช่างสมชาย การาจ', item.shopName);
  check('history total is the approved quote', item.hasTotal === true && item.total === 1500, `${item.total}`);
  check('history rating + comment', item.rating === 4 && item.reviewComment === 'งานเร็ว ราคาโอเค', `${item.rating}`);
  check('history vehicle id', item.vehicleId === vehicleId, item.vehicleId);
  check('history service codes', Array.isArray(item.serviceCodes) && item.serviceCodes.includes('BRAKE_PAD_REPLACE'), JSON.stringify(item.serviceCodes));
  check('history completedAt is set', Boolean(item.completedAt), item.completedAt);
}

const filtered = await request('GET', `/repair-history?vehicleId=${vehicleId}&pageSize=50`, { token: customer });
check(
  'history filtered by vehicle',
  filtered.status === 200 && filtered.json.items.every((entry) => entry.vehicleId === vehicleId) && filtered.json.items.length >= 1,
  `status ${filtered.status} count ${filtered.json.items?.length}`,
);

const otherVehicle = await request('GET', `/repair-history?vehicleId=${freshVehicleId}`, { token: customer });
check('history of a vehicle without jobs is empty', otherVehicle.status === 200 && otherVehicle.json.totalCount === 0, `total ${otherVehicle.json.totalCount}`);

// --- maintenance reminders
const reminders = await request('GET', '/maintenance-reminders', { token: customer });
check('reminders 200', reminders.status === 200, `status ${reminders.status}`);
const mine = (reminders.json.items ?? []).filter((entry) => entry.vehicleId === vehicleId);
const fresh = (reminders.json.items ?? []).filter((entry) => entry.vehicleId === freshVehicleId);
check('vehicle with history has 2 reminders', mine.length === 2, `${mine.length}`);
check(
  'just finished job is upcoming',
  mine.every((entry) => entry.status === 'upcoming' && entry.daysLeft > 0),
  mine.map((entry) => `${entry.code}=${entry.status}/${entry.daysLeft}`).join(','),
);
check('reminder has due date and label', mine.every((entry) => Boolean(entry.dueAt) && entry.vehicleLabel.includes('Yaris')), mine[0]?.vehicleLabel);
check('vehicle without history is noHistory', fresh.length === 1 && fresh[0].status === 'noHistory' && fresh[0].code === 'CHECK_UP', JSON.stringify(fresh));

// --- rights
const shopHistory = await request('GET', '/repair-history', { token: shop });
check('shop owner history -> 403', shopHistory.status === 403, `status ${shopHistory.status}`);
const shopReminders = await request('GET', '/maintenance-reminders', { token: shop });
check('shop owner reminders -> 403', shopReminders.status === 403, `status ${shopReminders.status}`);
const noToken = await request('GET', '/repair-history');
check('no token -> 401', noToken.status === 401, `status ${noToken.status}`);

finish();
