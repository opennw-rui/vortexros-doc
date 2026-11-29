# IP Tunnel

按封装方式选择 GRE、IPIP 或静态 VXLAN。GRE 和 IPIP 提供三层隧道；VXLAN 在 IP 网络上承载二层业务，接入口、VNI 和桥域的配置方式与三层 Tunnel 不同。需要 BGP 动态发现远端时使用独立的 EVPN 专题。

```{toctree}
:maxdepth: 1

/operator/06-tunnels/gre
/operator/06-tunnels/ip-in-ip
/operator/06-tunnels/vxlan-static
```
