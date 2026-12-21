import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { WhistleClient, Lane } from "./whistle/dist/index.js";
import { Client as Search, Mode } from "./searchlight/dist/index.js";
import { Client as Documents } from "./flashlight/dist/index.js";

const options = product => ({
  namespace: "flint", baseUrl: process.argv[2],
  ca: readFileSync("/test/server/ca.pem"),
  cert: readFileSync("/test/" + product + "/cert.pem"),
  key: readFileSync("/test/" + product + "/key.pem"),
});
const receipt = await new WhistleClient(options("whistle")).lookupPublish({topic:"jobs", id:"job-shared"});
assert.ok(receipt.duplicate);
const index = await new Search(options("searchlight")).describeIndex("flint","articles");
assert.ok(index.epoch.length);
const doc = await new Documents(options("flashlight")).namespace("flint").get({collection:"tickets", id:"shared"});
assert.equal(doc.fields.status.kind.value, "shared");
if (process.argv[3] === "read") console.log("Three Node SDKs read Go data through the surviving replica");

if (process.argv[3] === "write") {
  const sender = new WhistleClient(options("whistle"));
  const worker = new WhistleClient(options("pull"));
  const signal = AbortSignal.timeout(17000);
  const sent = await sender.publish({message:{topic:"jobs",id:"node",data:Buffer.from("node")}});
  const {delivery,receipt} = await worker.pull({subscription:"pull",lane:Lane.NORMAL,partition:0,consumer:"node"}, {signal});
  assert.equal(delivery.publicationId,sent.publicationId);
  await worker.ack({receipt});

  const search = new Search(options("searchlight"));
  const route = {namespace:"flint",index:"articles",epoch:index.epoch};
  await search.write({...route,changes:[{type:"put",id:"node",version:1n,fields:[{name:"body",text:"nodeclient"}]}]});
  const {hits} = await search.search({...route,text:"nodeclient",mode:Mode.ALL});
  assert.equal(hits[0].id,"node");

  const db = new Documents(options("flashlight")).namespace("flint");
  const key = {collection:"tickets",id:"node"};
  await db.put(key,{status:"node"});
  assert.equal((await db.get(key)).fields.status.kind.value,"node");
  const sub = {consumer:"subscriber",partition:0};
  for await (const frame of db.watchChanges(sub,{signal})) {
    if (!frame.changes.length) continue;
    assert.equal(frame.changes[0].key.id,"node");
    await db.ackChanges(sub,frame.ackToken,{signal});
    console.log("Node Publish/Pull/Ack, Write/Search, Put/Get and WatchChanges/AckChanges passed");
    break;
  }
}
