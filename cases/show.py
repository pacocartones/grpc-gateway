import json, sys
d = json.load(open(sys.argv[1]))
for p, item in d['paths'].items():
    for m, o in item.items():
        if isinstance(o, dict) and 'requestBody' in o:
            s = o['requestBody']['content']['application/json']['schema']
            show = {k: v.get('$ref', v.get('type')) for k, v in sorted(s.get('properties', {}).items())}
            print('CASE', m.upper(), p, s.get('$ref', 'inline'), show, 'required', s.get('required'))
print('COMPONENTS', sorted(d['components']['schemas']))
