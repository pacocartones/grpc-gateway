import json, sys
tag, f = sys.argv[1:3]
d = json.load(open(f))
defs = d['definitions']
for p, item in d['paths'].items():
    for m, o in item.items():
        for q in o.get('parameters', []):
            if q['in'] == 'body':
                r = q['schema'].get('$ref', '').split('/')[-1]
                s = defs[r] if r else q['schema']
                print(tag, 'BODY', m.upper(), p, r or 'inline', {k: sorted(v.get('properties', {})) for k, v in sorted(s.get('properties', {}).items())}, 'required', s.get('required'))
        if m == 'get':
            r = o['responses']['200']
            print(tag, 'RESP', p, json.dumps(r['schema'], sort_keys=True), '|', r['description'])
