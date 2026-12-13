// The request form payload: vehicleId + serviceCodes, and its checks.
import { check, finish, login, request } from './client.mjs';

const customer = await login('customer@vehicleassist.local', 'Customer@1234');
const shop = await login('somchai.shop@vehicleassist.local', 'Shop@1234');
const admin = await login('admin@vehicleassist.local', 'Admin@1234');

// --- the form payload: vehicleId + serviceCodes together
const stamp = Date.now().toString().slice(-6);
const vehicle = await request('POST', '/vehicles', {
  token: customer,
  body: {
    vehicleType: 'car',
    brand: 'Mazda',
    model: '2',
    year: 2019,
    plateNumber: `ฒต ${stamp}`,
    currentMileage: 64000,
  },
});
const vehicleId = vehicle.json.id;
check('create vehicle', vehicle.status === 201 && Boolean(vehicleId), `status ${vehicle.status}`);

const created = await request('POST', '/service-requests', {
  token: customer,
  body: {
    vehicleId,
    vehicleType: 'car',
    contactPhone: '0899999999',
    province: 'กรุงเทพมหานคร',
    addressLine: 'ถนนสุขุมวิท 71',
    issueDescription: 'ทดสอบฟอร์มส่งรถและรหัสบริการ',
    serviceCodes: ['BRAKE_PAD_REPLACE', 'OIL_CHANGE'],
  },
});
const requestId = created.json.id;
check('request 201 with vehicleId', created.status === 201 && created.json.vehicleId === vehicleId, `status ${created.status} ${JSON.stringify(created.json.errors ?? '')}`);
check(
  'request keeps the service codes',
  JSON.stringify(created.json.serviceCodes) === JSON.stringify(['BRAKE_PAD_REPLACE', 'OIL_CHANGE']),
  JSON.stringify(created.json.serviceCodes),
);

// --- the backend refuses unknown codes and a vehicle of another owner
const badCode = await request('POST', '/service-requests', {
  token: customer,
  body: {
    vehicleId,
    vehicleType: 'car',
    province: 'กรุงเทพมหานคร',
    addressLine: 'ถนนสุขุมวิท 71',
    issueDescription: 'รหัสบริการผิด',
    serviceCodes: ['NOT_A_REAL_SERVICE'],
  },
});
check('unknown service code -> 422 serviceCodes', badCode.status === 422 && Boolean(badCode.json.errors?.serviceCodes), `status ${badCode.status}`);

const adminVehicle = await request('POST', '/vehicles', {
  token: admin,
  body: { vehicleType: 'car', brand: 'Toyota', model: 'Hilux', year: 2022, plateNumber: `บง ${stamp}`, currentMileage: 20000 },
});
const foreign = await request('POST', '/service-requests', {
  token: customer,
  body: {
    vehicleId: adminVehicle.json.id,
    vehicleType: 'car',
    province: 'กรุงเทพมหานคร',
    addressLine: 'ถนนสุขุมวิท 71',
    issueDescription: 'รถของคนอื่น',
  },
});
check('vehicle of another owner -> 403', foreign.status === 403, `status ${foreign.status}`);

const badVehicle = await request('POST', '/service-requests', {
  token: customer,
  body: {
    vehicleId: '000000000000000000000000',
    vehicleType: 'car',
    province: 'กรุงเทพมหานคร',
    addressLine: 'ถนนสุขุมวิท 71',
    issueDescription: 'รถไม่มีจริง',
  },
});
check('unknown vehicle -> 422 vehicleId', badVehicle.status === 422 && Boolean(badVehicle.json.errors?.vehicleId), `status ${badVehicle.status}`);

// --- finish the job so it reaches the history of this vehicle
await request('POST', `/service-requests/${requestId}/accept`, { token: shop, body: {} });
const quote = await request('POST', `/service-requests/${requestId}/quotes`, {
  token: shop,
  body: { items: [{ name: 'เปลี่ยนผ้าเบรก', price: 1300 }, { name: 'เปลี่ยนน้ำมันเครื่อง', price: 900 }] },
});
await request('POST', `/service-requests/${requestId}/quotes/${quote.json.id}/approve`, { token: customer, body: {} });
for (const status of ['onTheWay', 'arrived', 'completed']) {
  await request('PUT', `/service-requests/${requestId}/status`, { token: shop, body: { status } });
}

const history = await request('GET', `/repair-history?vehicleId=${vehicleId}`, { token: customer });
const item = (history.json.items ?? []).find((entry) => entry.requestId === requestId);
check('history is linked to the vehicle', Boolean(item), `total ${history.json.totalCount}`);
if (item) {
  check('history has the approved total', item.hasTotal === true && item.total === 2200, `${item.total}`);
  check('history has the service codes', item.serviceCodes.includes('BRAKE_PAD_REPLACE'), JSON.stringify(item.serviceCodes));
}

const reminders = await request('GET', '/maintenance-reminders', { token: customer });
const mine = (reminders.json.items ?? []).filter((entry) => entry.vehicleId === vehicleId);
check('reminders now start from this job', mine.length === 2 && mine.every((entry) => entry.status === 'upcoming'), JSON.stringify(mine.map((e) => `${e.code}:${e.status}`)));

finish();
