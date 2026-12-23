import ipaddress
from pathlib import Path
import socket
import struct
import sys


interface = 'Ethernet0'
root = Path(sys.argv[1])
link = socket.if_nametoindex(interface)
link_local = socket.inet_pton(socket.AF_INET6, 'fe80::15')
duid = bytes.fromhex('00030001525400f01501')
prefix = ipaddress.IPv6Address('2001:db8:120:100::').packed


def option(code, content):
    return struct.pack('!HH', code, len(content)) + content


def options(data):
    result = {}
    while len(data) >= 4:
        code, size = struct.unpack_from('!HH', data)
        result[code] = data[4:4 + size]
        data = data[4 + size:]
    return result


with socket.socket(socket.AF_INET6, socket.SOCK_DGRAM) as server:
    server.bind(('::', 547))
    server.setsockopt(socket.IPPROTO_IPV6, socket.IPV6_RECVPKTINFO, 1)
    server.setsockopt(socket.IPPROTO_IPV6, socket.IPV6_JOIN_GROUP,
                      socket.inet_pton(socket.AF_INET6, 'ff02::1:2') + struct.pack('@I', link))
    print('READY PD peer on private TAP', flush=True)
    while True:
        data, ancillary, _, source = server.recvmsg(4096, socket.CMSG_SPACE(20))
        destination = next(socket.inet_ntop(socket.AF_INET6, value[:16])
                           for level, kind, value in ancillary
                           if level == socket.IPPROTO_IPV6 and kind == socket.IPV6_PKTINFO)
        kind = data[0]
        fields = options(data[4:])
        if kind not in (1, 3, 5, 6) or 1 not in fields or 25 not in fields:
            continue
        withdraw = (root / 'withdraw').exists()
        if withdraw and kind not in (5, 6):
            continue
        valid, preferred = (0, 0) if withdraw else (120, 90)
        timers = (0, 0) if withdraw else (30, 60)
        iaprefix = option(26, struct.pack('!IIB', preferred, valid, 56) + prefix)
        pd = fields[25][:4] + struct.pack('!II', *timers) + iaprefix
        response = bytes([2 if kind == 1 else 7]) + data[1:4]
        response += option(1, fields[1]) + option(2, duid) + option(25, pd)
        if 3 in fields:
            address = ipaddress.IPv6Address('2001:db8:20::d').packed
            response += option(3, fields[3][:4] + struct.pack('!II', 30, 60) +
                               option(5, address + struct.pack('!II', 90, 120)))
        server.sendmsg([response], [(socket.IPPROTO_IPV6, socket.IPV6_PKTINFO, link_local + struct.pack('@I', link))],
                       0, (source[0], 546, 0, link))
        print(f'input={kind}, xid={data[1:4].hex()}, prefix=2001:db8:120:100::/56, valid={valid}, ia_na={3 in fields}, destination={destination}', flush=True)
