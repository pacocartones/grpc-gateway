import json, sys
d = json.load(open(sys.argv[1]))
def res(s):
    while '$ref' in s:
        s = d['components']['schemas'][s['$ref'].split('/')[-1]]
    return s
for p, item in d['paths'].items():
    for m, o in item.items():
        if isinstance(o, dict) and 'requestBody' in o:
            s = o['requestBody']['content']['application/json']['schema']
            q = res(s).get('properties', {})
            print('V3 BODY', m.upper(), p, s.get('$ref', 'inline'), {k: sorted(res(v).get('properties', {})) for k, v in sorted(q.items())})
