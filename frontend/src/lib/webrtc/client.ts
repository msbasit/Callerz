import type { ICEConfig } from '$lib/api';

export type PeerConnectionMap = Map<string, RTCPeerConnection>;

export class WebRTCClient {
  localStream: MediaStream | null = null;
  screenStream: MediaStream | null = null;
  peers: PeerConnectionMap = new Map();
  iceConfig: RTCConfiguration = { iceServers: [] };
  onRemoteStream: ((userId: string, stream: MediaStream) => void) | null = null;
  onPeerLeft: ((userId: string) => void) | null = null;
  sendSignal: ((type: string, payload: object) => void) | null = null;

  configure(ice: ICEConfig) {
    this.iceConfig = { iceServers: ice.iceServers };
  }

  async startLocal(audio = true, video = true) {
    this.localStream = await navigator.mediaDevices.getUserMedia({ audio, video });
    return this.localStream;
  }

  async startScreen() {
    this.screenStream = await navigator.mediaDevices.getDisplayMedia({ video: true, audio: true });
    return this.screenStream;
  }

  stopScreen() {
    this.screenStream?.getTracks().forEach((t) => t.stop());
    this.screenStream = null;
  }

  stopLocal() {
    this.localStream?.getTracks().forEach((t) => t.stop());
    this.localStream = null;
    this.peers.forEach((pc) => pc.close());
    this.peers.clear();
  }

  async connectToPeer(remoteUserId: string, localUserId: string, polite: boolean) {
    if (this.peers.has(remoteUserId)) return;

    const pc = new RTCPeerConnection(this.iceConfig);
    this.peers.set(remoteUserId, pc);

    this.localStream?.getTracks().forEach((track) => {
      pc.addTrack(track, this.localStream!);
    });

    pc.ontrack = (ev) => {
      this.onRemoteStream?.(remoteUserId, ev.streams[0]);
    };

    pc.onicecandidate = (ev) => {
      if (ev.candidate) {
        this.sendSignal?.('webrtc.ice', {
          to: remoteUserId,
          candidate: ev.candidate.candidate,
          sdpMid: ev.candidate.sdpMid,
          sdpMLineIndex: ev.candidate.sdpMLineIndex
        });
      }
    };

    if (localUserId < remoteUserId) {
      const offer = await pc.createOffer();
      await pc.setLocalDescription(offer);
      this.sendSignal?.('webrtc.offer', { to: remoteUserId, sdp: offer.sdp });
    }
  }

  async handleOffer(from: string, sdp: string) {
    let pc = this.peers.get(from);
    if (!pc) {
      pc = new RTCPeerConnection(this.iceConfig);
      this.peers.set(from, pc);
      this.localStream?.getTracks().forEach((track) => {
        pc!.addTrack(track, this.localStream!);
      });
      pc.ontrack = (ev) => this.onRemoteStream?.(from, ev.streams[0]);
      pc.onicecandidate = (ev) => {
        if (ev.candidate) {
          this.sendSignal?.('webrtc.ice', {
            to: from,
            candidate: ev.candidate.candidate,
            sdpMid: ev.candidate.sdpMid,
            sdpMLineIndex: ev.candidate.sdpMLineIndex
          });
        }
      };
    }
    await pc.setRemoteDescription({ type: 'offer', sdp });
    const answer = await pc.createAnswer();
    await pc.setLocalDescription(answer);
    this.sendSignal?.('webrtc.answer', { to: from, sdp: answer.sdp });
  }

  async handleAnswer(from: string, sdp: string) {
    const pc = this.peers.get(from);
    if (pc) await pc.setRemoteDescription({ type: 'answer', sdp });
  }

  async handleIce(from: string, candidate: string, sdpMid?: string | null, sdpMLineIndex?: number | null) {
    const pc = this.peers.get(from);
    if (pc && candidate) {
      await pc.addIceCandidate({
        candidate,
        sdpMid: sdpMid ?? undefined,
        sdpMLineIndex: sdpMLineIndex ?? undefined
      });
    }
  }

  removePeer(userId: string) {
    this.peers.get(userId)?.close();
    this.peers.delete(userId);
    this.onPeerLeft?.(userId);
  }

  toggleMute(audio: boolean) {
    this.localStream?.getAudioTracks().forEach((t) => (t.enabled = audio));
    this.sendSignal?.('media.mute', { audio });
  }

  toggleVideo(video: boolean) {
    this.localStream?.getVideoTracks().forEach((t) => (t.enabled = video));
    this.sendSignal?.('media.mute', { video });
  }
}
